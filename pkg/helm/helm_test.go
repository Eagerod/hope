package helm

import (
	"testing"
)

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// Implemented as a suite to allow manipulating the helm wrapper func.
type HelmTestSuite struct {
	suite.Suite

	originalExecHelm ExecHelmFunc
	originalGetHelm  GetHelmFunc
}

func (s *HelmTestSuite) SetupTest() {
	s.originalExecHelm = ExecHelm
	s.originalGetHelm = GetHelm
}

func (s *HelmTestSuite) TeardownTest() {
	ExecHelm = s.originalExecHelm
	GetHelm = s.originalGetHelm
}

// Actual test method to run the suite
func TestHelm(t *testing.T) {
	suite.Run(t, new(HelmTestSuite))
}

func (s *HelmTestSuite) TestIsOCIChart() {
	t := s.T()

	assert.True(t, IsOCIChart("oci://registry.example.com/charts/foo"))
	assert.True(t, IsOCIChart("oci://ghcr.io/org/chart"))
	// The scheme check is case-sensitive, matching helm's own behavior.
	assert.False(t, IsOCIChart("OCI://registry.example.com/charts/foo"))
	// Classic repo-style chart references are not OCI.
	assert.False(t, IsOCIChart("foo/bar"))
	assert.False(t, IsOCIChart(""))
}

func (s *HelmTestSuite) TestHasRepo() {
	t := s.T()

	r := ""
	GetHelm = func(args ...string) (string, error) {
		assert.Equal(t, args, []string{"repo", "list"})
		return r, nil
	}

	r = "NAME     	URL\ntest	https://example.com/charts/"
	hasRepo, err := HasRepo("test", "https://example.com/charts/")
	assert.NoError(t, err)
	assert.True(t, hasRepo)

	r = "NAME     	URL\ntest	https://example.com/charts/"
	hasRepo, err = HasRepo("test", "https://example.com/charts")
	assert.NoError(t, err)
	assert.True(t, hasRepo)

	r = "NAME     	URL\ntest	https://example.com/charts"
	hasRepo, err = HasRepo("test", "https://example.com/charts")
	assert.NoError(t, err)
	assert.True(t, hasRepo)

	r = "NAME     	URL\ntest	https://example.com/charts"
	hasRepo, err = HasRepo("test", "https://example.com/charts/")
	assert.NoError(t, err)
	assert.True(t, hasRepo)

	r = "NAME     	URL"
	hasRepo, err = HasRepo("test", "https://example.com/charts/")
	assert.NoError(t, err)
	assert.False(t, hasRepo)

	r = "NAME     	URL\ntest	https://example.com/strahc"
	hasRepo, err = HasRepo("test", "https://example.com/charts")
	if assert.Error(t, err) {
		assert.Equal(t, "local helm repo 'test' has a different url than expected", err.Error())
	}
	assert.False(t, hasRepo)

	// Malformed lines (fewer than two fields, e.g. a bare repo name with
	//   no URL) must not trigger an out of bounds access, and must not
	//   match during lookup.
	r = "NAME      \tURL\ntest\nother\thttps://example.com/charts"
	hasRepo, err = HasRepo("test", "https://example.com/charts")
	assert.NoError(t, err)
	assert.False(t, hasRepo)

	// Empty lines in the repo list output must be skipped.
	r = "NAME      \tURL\n\ntest\thttps://example.com/charts\n"
	hasRepo, err = HasRepo("test", "https://example.com/charts")
	assert.NoError(t, err)
	assert.True(t, hasRepo)
}
