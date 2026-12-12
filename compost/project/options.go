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

package project

import (
	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/docker/compose/v5/pkg/api"
)

// Opt is a configuration option for loading and validating compose projects.
type Opt func(*Options) error

// Options stores the configuration options when loading and validating compose
// projects.
type Options struct {
	ProjectLoadOpts api.ProjectLoadOptions
}

// WithInterpolation configures loading of a compose project to interpolate
// variables. Please note that this is the default.
func WithInterpolation() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithInterpolation(true))
		return nil
	}
}

// WithoutInterpolation configures loading of a composer project without any
// variable interpolation.
func WithoutInterpolation() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithInterpolation(false))
		return nil
	}
}

// WithNormalization configures loading of a compose project to normalize it
// into canonical representation, such as normalizing port and volume
// definitions. Please note that this is the default.
func WithNormalization() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithNormalization(true))
		return nil
	}
}

// WithoutNormalization configures loading of a compose project to not normalize
// it into canonical representation, thus, for instance, keeping short port and
// volume definitions.
func WithoutNormalization() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithNormalization(false))
		return nil
	}
}

// WithConsistency configures loading of a compose project to check
// consistency between its resources. Please note that this is the default.
func WithConsistency() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithConsistency(true))
		return nil
	}
}

// WithoutConsistency configures loading of a compose project without
// checking consistency between its resources.
func WithoutConsistency() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithConsistency(false))
		return nil
	}
}

// WithResolvedPaths configures loading of a compose project to resolve
// relative paths. Please note that this is the default in Docker Compose.
func WithResolvedPaths() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithResolvedPaths(true))
		return nil
	}
}

// WithoutResolvedPaths configures loading of a compose project without
// resolving relative paths.
func WithoutResolvedPaths() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithResolvedPaths(false))
		return nil
	}
}

// WithOsEnv configures loading of a compose project to use the process
// environment for variable interpolation.
func WithOsEnv() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithOsEnv)
		return nil
	}
}

// WithDotEnv configures loading of a compose project to use the default
// .env file for variable interpolation.
func WithDotEnv() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithDotEnv)
		return nil
	}
}

// WithEnv configures additional environment variables for variable
// interpolation.
func WithEnv(env ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithEnv(env))
		return nil
	}
}

// WithEnvFiles configures additional environment files for variable
// interpolation.
func WithEnvFiles(paths ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithEnvFiles(paths...))
		return nil
	}
}

// WithProfiles configures the profiles to activate.
func WithProfiles(profiles ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithProfiles(profiles))
		return nil
	}
}

// WithDefaultProfiles configures the default profiles to activate.
func WithDefaultProfiles(profiles ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithDefaultProfiles(profiles...))
		return nil
	}
}

// WithSelectedServices configures loading of a compose project to include
// only the specified services and their dependencies.
func WithSelectedServices(services ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithSelectedServices(services...))
		return nil
	}
}

// WithProjectName configures the project name.
func WithProjectName(name string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithName(name))
		return nil
	}
}

// WithWorkingDirectory configures the project working directory.
func WithWorkingDirectory(dir string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithWorkingDirectory(dir))
		return nil
	}
}

// WithoutEnvironmentResolution configures loading of a compose project
// without resolving service environment variables.
func WithoutEnvironmentResolution() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithoutEnvironmentResolution)
		return nil
	}
}

// WithoutLabelsResolution configures loading of a compose project without
// resolving label_file entries into service labels.
func WithoutLabelsResolution() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithoutLabelsResolution)
		return nil
	}
}

// WithoutUnnecessaryResources configures loading of a compose project to
// drop resources not referenced by the selected services.
func WithoutUnnecessaryResources() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(o.ProjectLoadOpts.ProjectOptionsFns, cli.WithoutUnnecessaryResources)
		return nil
	}
}
