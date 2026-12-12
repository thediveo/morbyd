// Copyright 2026 Harald Albrecht.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package compost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/compose-spec/compose-go/v2/types"
	"github.com/docker/cli/cli/command"
	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/compose/v5/pkg/compose"
	"github.com/moby/moby/client"

	"github.com/thediveo/morbyd/v2"
	"github.com/thediveo/morbyd/v2/compost/project"
)

// Project wraps a compose project.
type Project struct {
	project   *types.Project
	composter api.Compose
	closeOnce sync.Once
}

func LoadAndValidate(ctx context.Context, session *morbyd.Session, opts ...project.Opt) (*Project, error) {
	var o project.Options
	for _, opt := range opts {
		if err := opt(&o); err != nil {
			return nil, err
		}
	}
	// In order to use compose SDK functionality beyond loading and validating,
	// such as building, creating and starting projects the compose SDK requires
	// a full-featured moby/Docker API client. Morbyd's focused-functionality
	// client isn't enough and we don't want to add bloat to the mock.
	apiClient, ok := session.Client().(client.APIClient)
	if !ok {
		return nil, errors.New("session must be created with a full-featured Moby SDK client.APIClient")
	}
	// Next, we have to create a Docker CLI, as this is what the compose SDK
	// expects for the features we want to use.
	dockercli, err := command.NewDockerCli(
		command.WithAPIClient(&nonClosingAPIClient{apiClient}),
		// do NOT assign this process' stdin to the Docker CLI!
		command.WithInputStream(io.NopCloser(strings.NewReader(""))),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create Docker CLI for session, reason: %w", err)
	}
	// Now we can finally get the compose SDK API, to be used with our Docker
	// CLI.
	composter, err := compose.NewComposeService(dockercli)
	if err != nil {
		_ = dockercli.Client().Close() // this IS a no-op, since we borrowed the Docker API client.
		return nil, fmt.Errorf("cannot create compose service, reason: %w", err)
	}
	// And finally, finally, load and validate the compose project...
	project, err := composter.LoadProject(ctx, o.ProjectLoadOpts)
	if err != nil {
		_ = dockercli.Client().Close() // this IS a no-op, since we borrowed the Docker API client.
		return nil, fmt.Errorf("cannot load project, reason: %w", err)
	}
	// TODO: register session close handler
	return &Project{
		project:   project,
		composter: composter,
	}, nil
}

// Close closes and releases associated resources. At the moment, it does
// nothing due to the somewhat weird compose SDK API where [api.Compose] does
// not feature any close operation. As [Project] borrows a [morbyd.Session] it
// must not close it, and the intermediate Docker [command.DockerCli] does not
// have any resources of its own to close and at the same time we prevent it
// from closing the borrowed moby SDK API client we passed to it. Sigh.
func (p *Project) Close(ctx context.Context) {
	type Closer interface{ Close() error }
	p.closeOnce.Do(func() {
		if closer, ok := p.composter.(Closer); ok {
			_ = closer.Close()
		}
	})
}

func (p *Project) handleSessionClose(s *morbyd.Session) {
	// TODO:
}

type nonClosingAPIClient struct{ client.APIClient }

func (c nonClosingAPIClient) Close() error { return nil }
