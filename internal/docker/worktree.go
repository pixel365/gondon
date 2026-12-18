package docker

import (
	"context"
	"fmt"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"

	mobyclient "github.com/moby/moby/client"
)

const RunLabel = "app.gondon.worktree-run"
const TreeLabel = "app.gondon.worktree"

func (c *Client) EngineID(ctx context.Context) (string, error) {
	info, err := c.api.Info(ctx, mobyclient.InfoOptions{})
	if err != nil {
		return "", err
	}
	if info.Info.ID == "" {
		return "", fmt.Errorf("the Docker engine returned an empty ID")
	}
	return info.Info.ID, nil
}

func (c *Client) RunPresent(ctx context.Context, id string) (bool, error) {
	list, err := c.api.ContainerList(
		ctx,
		mobyclient.ContainerListOptions{All: true, Filters: mobyclient.Filters{}.Add("label", RunLabel+"="+id)},
	)
	if err != nil {
		return false, err
	}
	waitCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for i := range list.Items {
		if list.Items[i].Labels[RunLabel] != id {
			continue
		}
		if list.Items[i].State != container.StateRemoving && list.Items[i].State != container.StateExited {
			return true, nil
		}
		// AutoRemove may still be reclaiming a stopped container after its exit event.
		if err := c.waitRemoved(waitCtx, list.Items[i].ID); err != nil {
			return false, err
		}
	}
	return false, nil
}

func (c *Client) waitRemoved(ctx context.Context, id string) error {
	wait := c.api.ContainerWait(
		ctx,
		id,
		mobyclient.ContainerWaitOptions{Condition: container.WaitConditionRemoved},
	)
	select {
	case result := <-wait.Result:
		if result.Error != nil {
			return fmt.Errorf("wait for container removal: %s", result.Error.Message)
		}
	case err := <-wait.Error:
		if !errdefs.IsNotFound(err) {
			return err
		}
	}
	return nil
}
