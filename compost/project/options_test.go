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
	"github.com/docker/compose/v5/pkg/api"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Project Options", func() {
	loadProject := func(opts Options) loader.Options {
		configPath := filepath.Join(GinkgoT().TempDir(), "compose.yaml")
		Expect(os.WriteFile(configPath, []byte(`
services:
  app:
    image: alpine
`), 0600)).To(Succeed())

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

		return loaderOpts
	}

	DescribeTable("configures loader options",
		func(opt Opt, field string, expected bool) {
			opts := Options{}
			Expect(opt(&opts)).To(Succeed())

			loaderOpts := loadProject(opts)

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

	DescribeTable("registers compose-go project options",
		func(opt Opt) {
			opts := Options{}
			Expect(opt(&opts)).To(Succeed())

			Expect(opts.ProjectLoadOpts.ProjectOptionsFns).To(HaveLen(1))
			Expect(opts.ProjectLoadOpts.ProjectOptionsFns[0]).NotTo(BeNil())

			// Ensure the registered option can be applied successfully.
			loadProject(opts)
		},
		Entry("OS environment", WithOsEnv()),
		Entry("dotenv", WithDotEnv()),
		Entry("environment variables", WithEnv("FOO=bar")),
		Entry("default profiles", WithDefaultProfiles("dev")),
		Entry("without environment resolution", WithoutEnvironmentResolution()),
		Entry("without labels resolution", WithoutLabelsResolution()),
		Entry("without unnecessary resources", WithoutUnnecessaryResources()),
	)

	DescribeTable("configures project load fields",
		func(opt Opt, field string, expected any) {
			opts := Options{}
			Expect(opt(&opts)).To(Succeed())

			value := reflect.ValueOf(opts.ProjectLoadOpts).FieldByName(field)
			Expect(value.IsValid()).To(BeTrue(), "unknown ProjectLoadOptions field: %s", field)
			Expect(value.Interface()).To(Equal(expected))
		},
		Entry("project name",
			WithProjectName("my-project"),
			"ProjectName", "my-project",
		),
		Entry("working directory",
			WithWorkingDirectory("/tmp/project"),
			"WorkingDir", "/tmp/project",
		),
		Entry("config paths",
			WithConfigPaths("compose.yaml", "compose.override.yaml"),
			"ConfigPaths", []string{"compose.yaml", "compose.override.yaml"},
		),
		Entry("environment files",
			WithEnvFiles(".env", ".env.local"),
			"EnvFiles", []string{".env", ".env.local"},
		),
		Entry("profiles",
			WithProfiles("dev", "debug"),
			"Profiles", []string{"dev", "debug"},
		),
		Entry("selected services",
			WithSelectedServices("api", "worker"),
			"Services", []string{"api", "worker"},
		),
		Entry("offline",
			WithOffline(true),
			"Offline", true,
		),
		Entry("all",
			WithAll(true),
			"All", true,
		),
		Entry("compatibility",
			WithCompatibility(true),
			"Compatibility", true,
		),
	)

	It("appends slice options across multiple calls", func() {
		opts := Options{}

		Expect(WithConfigPaths("compose.yaml")(&opts)).To(Succeed())
		Expect(WithConfigPaths("compose.override.yaml", "compose.dev.yaml")(&opts)).To(Succeed())

		Expect(WithEnvFiles(".env")(&opts)).To(Succeed())
		Expect(WithEnvFiles(".env.local", ".env.dev")(&opts)).To(Succeed())

		Expect(WithProfiles("dev")(&opts)).To(Succeed())
		Expect(WithProfiles("debug", "monitoring")(&opts)).To(Succeed())

		Expect(WithSelectedServices("api")(&opts)).To(Succeed())
		Expect(WithSelectedServices("worker", "db")(&opts)).To(Succeed())

		Expect(WithInsecureRegistries("localhost:5000")(&opts)).To(Succeed())
		Expect(WithInsecureRegistries("registry.local")(&opts)).To(Succeed())

		Expect(opts.ProjectLoadOpts.ConfigPaths).To(Equal([]string{
			"compose.yaml",
			"compose.override.yaml",
			"compose.dev.yaml",
		}))

		Expect(opts.ProjectLoadOpts.EnvFiles).To(Equal([]string{
			".env",
			".env.local",
			".env.dev",
		}))

		Expect(opts.ProjectLoadOpts.Profiles).To(Equal([]string{
			"dev",
			"debug",
			"monitoring",
		}))

		Expect(opts.ProjectLoadOpts.Services).To(Equal([]string{
			"api",
			"worker",
			"db",
		}))

		Expect(opts.ProjectLoadOpts.OCI.InsecureRegistries).To(Equal([]string{
			"localhost:5000",
			"registry.local",
		}))
	})

	It("appends load listeners across multiple calls", func() {
		opts := Options{}

		listener1 := api.LoadListener(func(string, map[string]any) {})
		listener2 := api.LoadListener(func(string, map[string]any) {})
		listener3 := api.LoadListener(func(string, map[string]any) {})

		Expect(WithLoadListeners(listener1)(&opts)).To(Succeed())
		Expect(WithLoadListeners(listener2, listener3)(&opts)).To(Succeed())

		Expect(opts.ProjectLoadOpts.LoadListeners).To(HaveLen(3))
		Expect(opts.ProjectLoadOpts.LoadListeners[0]).NotTo(BeNil())
		Expect(opts.ProjectLoadOpts.LoadListeners[1]).NotTo(BeNil())
		Expect(opts.ProjectLoadOpts.LoadListeners[2]).NotTo(BeNil())
	})

	It("configures unsupported attribute callback", func() {
		opts := Options{}

		called := false
		callback := func([]api.UnsupportedAttribute) {
			called = true
		}

		Expect(WithOnUnsupportedAttribute(callback)(&opts)).To(Succeed())
		Expect(opts.ProjectLoadOpts.OnUnsupportedAttribute).NotTo(BeNil())

		opts.ProjectLoadOpts.OnUnsupportedAttribute(nil)
		Expect(called).To(BeTrue())
	})

	It("configures additional project options functions", func() {
		opts := Options{}

		fn1 := cli.WithInterpolation(false)
		fn2 := cli.WithNormalization(false)

		Expect(WithProjectOptionsFns(fn1)(&opts)).To(Succeed())
		Expect(WithProjectOptionsFns(fn2)(&opts)).To(Succeed())

		Expect(opts.ProjectLoadOpts.ProjectOptionsFns).To(HaveLen(2))
	})

	It("applies scalar options in order, with the last option taking precedence", func() {
		opts := Options{}

		Expect(WithProjectName("first")(&opts)).To(Succeed())
		Expect(WithProjectName("second")(&opts)).To(Succeed())

		Expect(WithWorkingDirectory("/tmp/first")(&opts)).To(Succeed())
		Expect(WithWorkingDirectory("/tmp/second")(&opts)).To(Succeed())

		Expect(WithOffline(true)(&opts)).To(Succeed())
		Expect(WithOffline(false)(&opts)).To(Succeed())

		Expect(WithAll(true)(&opts)).To(Succeed())
		Expect(WithAll(false)(&opts)).To(Succeed())

		Expect(WithCompatibility(true)(&opts)).To(Succeed())
		Expect(WithCompatibility(false)(&opts)).To(Succeed())

		Expect(opts.ProjectLoadOpts.ProjectName).To(Equal("second"))
		Expect(opts.ProjectLoadOpts.WorkingDir).To(Equal("/tmp/second"))
		Expect(opts.ProjectLoadOpts.Offline).To(BeFalse())
		Expect(opts.ProjectLoadOpts.All).To(BeFalse())
		Expect(opts.ProjectLoadOpts.Compatibility).To(BeFalse())
	})

	It("applies compose-go options in order, with the last option taking precedence", func() {
		opts := Options{}

		Expect(WithInterpolation()(&opts)).To(Succeed())
		Expect(WithoutInterpolation()(&opts)).To(Succeed())

		loaderOpts := loadProject(opts)

		Expect(loaderOpts.SkipInterpolation).To(BeTrue())
	})

	Context("OCI options", func() {

		It("configures OCI options", func() {
			opts := Options{}

			oci := api.OCIOptions{
				InsecureRegistries: []string{
					"localhost:5000",
					"registry.local",
				},
			}

			Expect(WithOCI(oci)(&opts)).To(Succeed())
			Expect(opts.ProjectLoadOpts.OCI).To(Equal(oci))
		})

		It("overwrites OCI options when called multiple times", func() {
			opts := Options{}

			first := api.OCIOptions{
				InsecureRegistries: []string{"localhost:5000"},
			}

			second := api.OCIOptions{
				InsecureRegistries: []string{"registry.local"},
			}

			Expect(WithOCI(first)(&opts)).To(Succeed())
			Expect(WithOCI(second)(&opts)).To(Succeed())

			Expect(opts.ProjectLoadOpts.OCI).To(Equal(second))
		})

	})

})
