package config

import (
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v4"
)

func validateConfigFields(node *yaml.Node) error {
	return validateNodeFields(node, reflect.TypeFor[Config](), "")
}

func validateNodeFields(node *yaml.Node, configurationType reflect.Type, location string) error {
	if node.Kind == yaml.DocumentNode {
		return validateNodeFields(node.Content[0], configurationType, location)
	}
	if node.Kind == yaml.AliasNode {
		return validateNodeFields(node.Alias, configurationType, location)
	}
	for configurationType.Kind() == reflect.Pointer {
		configurationType = configurationType.Elem()
	}
	if node.Kind == yaml.MappingNode &&
		(configurationType.Kind() == reflect.Struct || configurationType.Kind() == reflect.Map) {
		return validateMappingFields(node, configurationType, location)
	}
	if node.Kind == yaml.SequenceNode && configurationType.Kind() == reflect.Slice {
		for index, child := range node.Content {
			if err := validateNodeFields(
				child,
				configurationType.Elem(),
				fmt.Sprintf("%s[%d]", location, index),
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func validateMappingFields(node *yaml.Node, configurationType reflect.Type, location string) error {
	for index := 0; index < len(node.Content); index += 2 {
		key, value := node.Content[index], node.Content[index+1]
		if key.Tag == "!!merge" {
			if err := validateMergeFields(value, configurationType, location); err != nil {
				return err
			}

			continue
		}
		fieldPath := key.Value
		if location != "" {
			fieldPath = location + "." + fieldPath
		}
		fieldType, found := configFieldType(configurationType, key.Value)
		if !found {
			return fmt.Errorf("unknown config field %q at line %d, column %d", fieldPath, key.Line, key.Column)
		}
		if err := validateNodeFields(value, fieldType, fieldPath); err != nil {
			return err
		}
	}

	return nil
}

func validateMergeFields(node *yaml.Node, configurationType reflect.Type, location string) error {
	if node.Kind == yaml.AliasNode {
		return validateMergeFields(node.Alias, configurationType, location)
	}
	if node.Kind != yaml.SequenceNode {
		return validateNodeFields(node, configurationType, location)
	}
	for _, child := range node.Content {
		if err := validateNodeFields(child, configurationType, location); err != nil {
			return err
		}
	}

	return nil
}

func configFieldType(configurationType reflect.Type, name string) (reflect.Type, bool) {
	if configurationType.Kind() == reflect.Map {
		return configurationType.Elem(), true
	}
	for field := range configurationType.Fields() {
		fieldName, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if field.IsExported() && fieldName == name {
			return field.Type, true
		}
	}

	return nil, false
}
