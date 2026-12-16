# Editor support

GONDON provides a JSON Schema for YAML configuration files. With a YAML editor
that supports JSON Schema, you can get property completion, descriptions,
suggestions for supported providers and policy actions, and diagnostics for
unknown keys or incorrect value types.

The schema is published with the documentation site at:

```text
https://pixel365.github.io/gondon/schemas/gondon.schema.json
```

You can also [download the schema](/schemas/gondon.schema.json) and associate a
local copy with your configuration. It uses JSON Schema Draft 7 and has no
external schema references.

## Associate one YAML file

`gondon init` includes the schema comment automatically in newly created
configuration files. For an existing file, add the comment as shown below.

In editors using
[YAML Language Server](https://github.com/redhat-developer/yaml-language-server#associating-schemas),
add this comment at the top of `.gondon.yaml`:

```yaml
# yaml-language-server: $schema=https://pixel365.github.io/gondon/schemas/gondon.schema.json
version: 1
image:
  name: debian
  tag: stable-slim
```

The same comment works with `.gondon.yml`, alternate project files selected
with `--config`, and the optional global `gondon/config.yaml`. It is a YAML
comment and does not change how GONDON loads the file.

For offline use, save a copy of the schema beside the configuration and use a
relative path instead:

```yaml
# yaml-language-server: $schema=./gondon.schema.json
```

Relative schema paths in this comment resolve from the YAML file's directory.
The [task-api example](https://github.com/pixel365/gondon/tree/main/examples/task-api)
includes schema comments in both project configurations.

## VS Code

Install the [YAML extension by Red Hat](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml).
Use the comment above, or associate configuration filenames through the
extension's
[`yaml.schemas` setting](https://github.com/redhat-developer/vscode-yaml#associating-schemas):

```json
{
  "yaml.schemas": {
    "https://pixel365.github.io/gondon/schemas/gondon.schema.json": [
      "**/.gondon.yaml",
      "**/.gondon.yml",
      "**/.gondon.*.yaml",
      "**/.gondon.*.yml"
    ]
  }
}
```

Add custom filenames explicitly if needed. For the global configuration, use a
schema comment or map its specific path rather than all files named
`config.yaml`.

## JetBrains IDEs

In IDEs with YAML and JSON Schema support, open **Settings → Languages &
Frameworks → Schemas and DTDs → JSON Schema Mappings**. Add a mapping with the
schema URL or a downloaded local file, select Draft 7, and associate the desired
GONDON configuration files or filename patterns. See
[JetBrains' schema mapping instructions](https://www.jetbrains.com/help/idea/json.html#ws_json_using_schemas).

## Inheritance and validation limits

The schema describes a configuration file before global and project settings
are merged. It therefore permits partial configurations, including `{}` and
sections that inherit required fields. For example, an audit section may
override only retention while inheriting its log directory. An explicit image
object still requires both `name` and `tag`, since images are replaced as a
whole. See [inheritance rules](./inheritance.md).

The schema supports `null` for clearing inherited sections and lists, and
preserves the distinction between an empty `env` filter and no filter. IDE
defaults and suggestions do not change GONDON's merge behavior.

Editor diagnostics do not replace runtime validation. The schema cannot load
your global defaults, expand environment variables, check host files, detect
overlapping normalized mount targets, or fully validate hostname and duration
rules. A partial file may pass editor validation while its merged configuration
is incomplete or invalid.

Inspect and validate the effective configuration with:

```sh
gondon config --verbose
gondon check
```

Environment files are read when starting the selected provider, so their
contents are not validated by the schema or these inspection commands.
