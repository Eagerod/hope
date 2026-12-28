package hope

import (
	"testing"
)

import (
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

import (
	"github.com/Eagerod/hope/pkg/kubeutil"
)

// Implemented as a suite to allow manipulating kubeutil.kubectl funcs
type KubectlJobsTestSuite struct {
	suite.Suite

	originalGetKubectl  func(kubectl *kubeutil.Kubectl, args ...string) (string, error)
	originalExecKubectl func(kubectl *kubeutil.Kubectl, args ...string) error
}

func (s *KubectlJobsTestSuite) SetupTest() {
	s.originalGetKubectl = kubeutil.GetKubectl
	s.originalExecKubectl = kubeutil.ExecKubectl
}

func (s *KubectlJobsTestSuite) TearDownTest() {
	kubeutil.GetKubectl = s.originalGetKubectl
	kubeutil.ExecKubectl = s.originalExecKubectl
}

// Actual test method to run the suite
func TestKubectlJobs(t *testing.T) {
	suite.Run(t, new(KubectlJobsTestSuite))
}

func (s *KubectlJobsTestSuite) TestGetJobStatus() {
	t := s.T()

	kubeutil.GetKubectl = func(kubectl *kubeutil.Kubectl, args ...string) (string, error) {
		return "SuccessCriteriaMet\nComplete", nil
	}

	kubectl := kubeutil.Kubectl{}
	status, err := GetJobStatus(log.WithFields(log.Fields{}), &kubectl, "default", "imaginary-job")
	assert.Nil(t, err)
	assert.Equal(t, status, JobStatusComplete)
}

func (s *KubectlJobsTestSuite) TestFollowLogsIfContainersRunning() {
	t := s.T()

	var kubectlArgs []string
	kubeutil.ExecKubectl = func(kubectl *kubeutil.Kubectl, args ...string) error {
		kubectlArgs = args
		return nil
	}

	kubectl := kubeutil.Kubectl{}
	err := FollowLogsIfContainersRunning(&kubectl, "some-namespace", "imaginary-job")
	assert.Nil(t, err)
	assert.Equal(t, []string{
		"logs", "-n", "some-namespace", "-f", "-l", "job-name=imaginary-job",
		"--all-containers", "--max-log-requests=50",
	}, kubectlArgs)
}
