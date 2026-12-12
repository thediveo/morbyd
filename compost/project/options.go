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
