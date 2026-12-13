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
	"io"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/docker/compose/v5/pkg/api"
)

// Opt is a configuration option for loading and validating compose projects.
type Opt func(*Options) error

// Options stores the configuration options when loading and validating compose
// projects.
type Options struct {
	Out             io.Writer
	ProjectLoadOpts api.ProjectLoadOptions
}

// WithOutput set the writer to which the output of the load and validation
// process is sent to.
func WithOutput(w io.Writer) Opt {
	return func(o *Options) error {
		o.Out = w
		return nil
	}
}

// WithProjectName configures the project name. Default empty name is to infer
// the project name from the directory.
func WithProjectName(name string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectName = name
		return nil
	}
}

// WithWorkingDirectory configures the project working directory.
func WithWorkingDirectory(dir string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.WorkingDir = dir
		return nil
	}
}

// WithConfigPaths configures the compose configuration file paths.
func WithConfigPaths(path string, more ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ConfigPaths = append(o.ProjectLoadOpts.ConfigPaths, path)
		o.ProjectLoadOpts.ConfigPaths = append(o.ProjectLoadOpts.ConfigPaths, more...)
		return nil
	}
}

// WithEnvFiles configures additional environment files for variable
// interpolation.
func WithEnvFiles(path string, more ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.EnvFiles = append(o.ProjectLoadOpts.EnvFiles, path)
		o.ProjectLoadOpts.EnvFiles = append(o.ProjectLoadOpts.EnvFiles, more...)
		return nil
	}
}

// WithProfiles configures the profiles to activate.
func WithProfiles(profile string, more ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.Profiles = append(o.ProjectLoadOpts.Profiles, profile)
		o.ProjectLoadOpts.Profiles = append(o.ProjectLoadOpts.Profiles, more...)
		return nil
	}
}

// WithSelectedServices configures loading of a compose project to include
// only the specified services and their dependencies.
func WithSelectedServices(service string, more ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.Services = append(o.ProjectLoadOpts.Services, service)
		o.ProjectLoadOpts.Services = append(o.ProjectLoadOpts.Services, more...)
		return nil
	}
}

// WithOffline configures loading of a compose project without remote resource
// loading.
func WithOffline(offline bool) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.Offline = offline
		return nil
	}
}

// WithAll configures loading of all resources, including resources not
// referenced by services.
func WithAll(all bool) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.All = all
		return nil
	}
}

// WithCompatibility configures loading of a compose project in v1
// compatibility mode.
func WithCompatibility(compatibility bool) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.Compatibility = compatibility
		return nil
	}
}

// WithLoadListeners configures listeners that receive events during project
// loading.
func WithLoadListeners(listener api.LoadListener, more ...api.LoadListener) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.LoadListeners = append(o.ProjectLoadOpts.LoadListeners, listener)
		o.ProjectLoadOpts.LoadListeners = append(o.ProjectLoadOpts.LoadListeners, more...)
		return nil
	}
}

// WithOnUnsupportedAttribute configures a callback that receives attributes
// detected as unsupported by the runtime.
func WithOnUnsupportedAttribute(fn func([]api.UnsupportedAttribute)) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.OnUnsupportedAttribute = fn
		return nil
	}
}

// WithOCI configures OCI options.
func WithOCI(oci api.OCIOptions) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.OCI = oci
		return nil
	}
}

// WithInsecureRegistries configures registries that can be accessed using
// insecure connections.
func WithInsecureRegistries(registry string, more ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.OCI.InsecureRegistries = append(
			o.ProjectLoadOpts.OCI.InsecureRegistries, registry,
		)
		o.ProjectLoadOpts.OCI.InsecureRegistries = append(
			o.ProjectLoadOpts.OCI.InsecureRegistries, more...,
		)
		return nil
	}
}

// WithProjectOptionsFns configures additional compose-go project options.
func WithProjectOptionsFns(fn cli.ProjectOptionsFn, more ...cli.ProjectOptionsFn) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns, fn,
		)
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns, more...,
		)
		return nil
	}
}

// WithInterpolation configures loading of a compose project to interpolate
// variables. Please note that this is the default.
func WithInterpolation() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithInterpolation(true),
		)
		return nil
	}
}

// WithoutInterpolation configures loading of a compose project without
// variable interpolation.
func WithoutInterpolation() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithInterpolation(false),
		)
		return nil
	}
}

// WithNormalization configures loading of a compose project to normalize it
// into canonical representation, such as normalizing port and volume
// definitions. Please note that this is the default.
func WithNormalization() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithNormalization(true),
		)
		return nil
	}
}

// WithoutNormalization configures loading of a compose project without
// normalizing it into canonical representation.
func WithoutNormalization() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithNormalization(false),
		)
		return nil
	}
}

// WithConsistency configures loading of a compose project to check
// consistency between its resources. Please note that this is the default.
func WithConsistency() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithConsistency(true),
		)
		return nil
	}
}

// WithoutConsistency configures loading of a compose project without
// checking consistency between its resources.
func WithoutConsistency() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithConsistency(false),
		)
		return nil
	}
}

// WithResolvedPaths configures loading of a compose project to resolve
// relative paths.
func WithResolvedPaths() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithResolvedPaths(true),
		)
		return nil
	}
}

// WithoutResolvedPaths configures loading of a compose project without
// resolving relative paths.
func WithoutResolvedPaths() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithResolvedPaths(false),
		)
		return nil
	}
}

// WithOsEnv configures loading of a compose project to use the process
// environment for variable interpolation.
func WithOsEnv() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithOsEnv,
		)
		return nil
	}
}

// WithDotEnv configures loading of a compose project to use the default
// .env file for variable interpolation.
func WithDotEnv() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithDotEnv,
		)
		return nil
	}
}

// WithEnv configures additional environment variables for variable
// interpolation.
func WithEnv(env ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithEnv(env),
		)
		return nil
	}
}

// WithDefaultProfiles configures the default profiles to activate.
func WithDefaultProfiles(profiles ...string) Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithDefaultProfiles(profiles...),
		)
		return nil
	}
}

// WithoutEnvironmentResolution configures loading of a compose project
// without resolving service environment variables.
func WithoutEnvironmentResolution() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithoutEnvironmentResolution,
		)
		return nil
	}
}

// WithoutLabelsResolution configures loading of a compose project without
// resolving label_file entries into service labels.
func WithoutLabelsResolution() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithoutLabelsResolution,
		)
		return nil
	}
}

// WithoutUnnecessaryResources configures loading of a compose project to
// drop resources not referenced by the selected services.
func WithoutUnnecessaryResources() Opt {
	return func(o *Options) error {
		o.ProjectLoadOpts.ProjectOptionsFns = append(
			o.ProjectLoadOpts.ProjectOptionsFns,
			cli.WithoutUnnecessaryResources,
		)
		return nil
	}
}
