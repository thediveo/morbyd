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
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/compose-spec/compose-go/v2/loader"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Project Options", func() {

	DescribeTable("configures loader options",
		func(ctx context.Context, opt Opt, field string, expected bool) {
			// we expect the option to apply cleanly...
			opts := Options{}
			Expect(opt(&opts)).To(Succeed())

			configPath := filepath.Join(GinkgoT().TempDir(), "compose.yaml")
			Expect(os.WriteFile(configPath, []byte(`
services:
  app:
    image: alpine
`), 0600)).To(Succeed())

			// Append a loader option after the configured options to capture
			// the resulting loader configuration after they have been applied;
			// the load options are otherwise unexported.
			var loaderOpts loader.Options
			fns := append(
				slices.Clone(opts.ProjectLoadOpts.ProjectOptionsFns),
				cli.WithLoadOptions(func(o *loader.Options) {
					loaderOpts = *o
				}),
			)

			projectOpts, err := cli.NewProjectOptions([]string{configPath}, fns...)
			Expect(err).NotTo(HaveOccurred())

			_, err = projectOpts.LoadProject(ctx)
			Expect(err).NotTo(HaveOccurred())

			value := reflect.ValueOf(loaderOpts).FieldByName(field)
			Expect(value.IsValid()).To(BeTrue(), "unknown loader.Options field: %s", field)
			Expect(value.Bool()).To(Equal(expected))
		},
		Entry("interpolation", WithInterpolation(), "SkipInterpolation", false),
		Entry("without interpolation", WithoutInterpolation(), "SkipInterpolation", true),
		Entry("normalization", WithNormalization(), "SkipNormalization", false),
		Entry("without normalization", WithoutNormalization(), "SkipNormalization", true),
		Entry("consistency", WithConsistency(), "SkipConsistencyCheck", false),
		Entry("without consistency", WithoutConsistency(), "SkipConsistencyCheck", true),
		Entry("resolved paths", WithResolvedPaths(), "ResolvePaths", true),
		Entry("without resolved paths", WithoutResolvedPaths(), "ResolvePaths", false),
	)

	It("applies options in order, with the last option taking precedence", func() {
		opts := Options{}
		Expect(WithInterpolation()(&opts)).To(Succeed())
		Expect(WithoutInterpolation()(&opts)).To(Succeed())

		configPath := filepath.Join(GinkgoT().TempDir(), "compose.yaml")
		Expect(os.WriteFile(configPath, []byte(`
services:
  app:
    image: alpine
`), 0600)).To(Succeed())

		// Capture the resulting loader configuration after all options
		// have been applied.
		var loaderOpts loader.Options
		fns := append(
			slices.Clone(opts.ProjectLoadOpts.ProjectOptionsFns),
			cli.WithLoadOptions(func(o *loader.Options) {
				loaderOpts = *o
			}),
		)

		projectOpts, err := cli.NewProjectOptions([]string{configPath}, fns...)
		Expect(err).NotTo(HaveOccurred())

		_, err = projectOpts.LoadProject(context.Background())
		Expect(err).NotTo(HaveOccurred())

		Expect(loaderOpts.SkipInterpolation).To(BeTrue())
	})

})
