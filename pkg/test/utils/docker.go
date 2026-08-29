package utils

import (
	"context"

	"github.com/moby/moby/client"
)

// DockerClient is a wrapper interface for the Docker library to support unit testing.
type DockerClient interface {
	VolumeCreate(ctx context.Context, options client.VolumeCreateOptions) (client.VolumeCreateResult, error)
	ImageSave(ctx context.Context, images []string, opts ...client.ImageSaveOption) (client.ImageSaveResult, error)
}
