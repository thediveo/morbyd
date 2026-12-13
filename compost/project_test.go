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

	"github.com/thediveo/morbyd/v2"
	"github.com/thediveo/morbyd/v2/compost/project"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/thediveo/success"
)

var _ = Describe("compose projects", func() {

	It("rejects nil sessions", func(ctx context.Context) {
		Expect(LoadAndValidate(ctx, nil)).Error().To(MatchError(ContainSubstring("nil session")))
	})

	It("fails to load an buggy compose project", func(ctx context.Context) {
		sess := Successful(morbyd.NewSession(ctx))
		DeferCleanup(sess.Close)

		Expect(LoadAndValidate(ctx, sess,
			project.WithConfigPaths("./testdata/compost/compose.yaml"),
			project.WithOutput(GinkgoWriter))).Error().To(
			MatchError(ContainSubstring("additional properties 'notworks' not allowed")))
	})

	It("loads a correct compose project", func(ctx context.Context) {
		sess := Successful(morbyd.NewSession(ctx))
		DeferCleanup(sess.Close)

		p := Successful(LoadAndValidate(ctx, sess,
			project.WithConfigPaths("./testdata/correct/compose.yaml"),
			project.WithOutput(GinkgoWriter)))
		p.Close(ctx)
	})

})
