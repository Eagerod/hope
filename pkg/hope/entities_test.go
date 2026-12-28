package hope

import (
	"testing"
)

import (
	"github.com/stretchr/testify/assert"
)

func TestResourceType(t *testing.T) {
	var tests = []struct {
		name   string
		value  ResourceType
		strval string
	}{
		{"ResourceTypeFile", ResourceTypeFile, "file"},
		{"ResourceTypeInline", ResourceTypeInline, "inline"},
		{"ResourceTypeDockerBuild", ResourceTypeDockerBuild, "docker"},
		{"ResourceTypeJob", ResourceTypeJob, "job"},
		{"ResourceTypeExec", ResourceTypeExec, "exec"},
		{"Improper ResourceType", 25, "%!ResourceType(25)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.strval, tt.value.String())
		})
	}
}

func TestGetType(t *testing.T) {
	var tests = []struct {
		name     string
		resource Resource
		err      bool
		expType  ResourceType
	}{
		{
			name:     "Resource with a file set",
			resource: Resource{Name: "file-res", File: "path/to/resource.yaml"},
			err:      false,
			expType:  ResourceTypeFile,
		},
		{
			name:     "Resource with inline content set",
			resource: Resource{Name: "inline-res", Inline: "kind: ConfigMap"},
			err:      false,
			expType:  ResourceTypeInline,
		},
		{
			name:     "Resource with a docker build path and tag set",
			resource: Resource{Name: "docker-res", Build: BuildSpec{Path: ".", Tag: "v1"}},
			err:      false,
			expType:  ResourceTypeDockerBuild,
		},
		{
			name:     "Resource with a docker build source and tag set",
			resource: Resource{Name: "docker-res", Build: BuildSpec{Source: "https://example.com/repo", Tag: "v1"}},
			err:      false,
			expType:  ResourceTypeDockerBuild,
		},
		{
			name:     "Resource with a job name set",
			resource: Resource{Name: "job-res", Job: "some-job"},
			err:      false,
			expType:  ResourceTypeJob,
		},
		{
			name:     "Resource with an exec selector and command set",
			resource: Resource{Name: "exec-res", Exec: ExecSpec{Selector: "app=foo", Command: []string{"echo", "hi"}}},
			err:      false,
			expType:  ResourceTypeExec,
		},
		{
			name: "Resource with a complete helm chart definition",
			resource: Resource{
				Name: "helm-res",
				Helm: HelmSpec{
					Release: "foo",
					Repo:    "stable",
					Path:    "https://example.com/charts",
					Chart:   "stable/foo",
				},
			},
			err:     false,
			expType: ResourceTypeHelm,
		},
		{
			name:     "Resource with no properties set",
			resource: Resource{Name: "empty"},
			err:      true,
			expType:  ResourceTypeUnknown,
		},
		{
			name:     "Resource with a docker build tag but no path or source",
			resource: Resource{Name: "incomplete-docker", Build: BuildSpec{Tag: "v1"}},
			err:      true,
			expType:  ResourceTypeUnknown,
		},
		{
			name:     "Resource with an exec selector but no command",
			resource: Resource{Name: "incomplete-exec", Exec: ExecSpec{Selector: "app=foo"}},
			err:      true,
			expType:  ResourceTypeUnknown,
		},
		{
			name: "Resource with helm properties but missing a chart",
			resource: Resource{
				Name: "incomplete-helm",
				Helm: HelmSpec{Release: "foo", Repo: "stable", Path: "https://example.com/charts"},
			},
			err:     true,
			expType: ResourceTypeUnknown,
		},
		{
			name:     "Resource with both a file and a job set",
			resource: Resource{Name: "ambiguous", File: "path/to/resource.yaml", Job: "some-job"},
			err:      true,
			expType:  ResourceTypeUnknown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := tt.resource
			gotType, err := resource.GetType()
			if tt.err {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expType, gotType)
		})
	}
}

func TestNodeRole(t *testing.T) {
	var tests = []struct {
		name   string
		value  NodeRole
		strval string
	}{
		{"NodeRoleHypervisor", NodeRoleHypervisor, "hypervisor"},
		{"NodeRoleLoadBalancer", NodeRoleLoadBalancer, "load-balancer"},
		{"NodeRoleMaster", NodeRoleMaster, "master"},
		{"NodeRoleMasterAndNode", NodeRoleMasterAndNode, "master+node"},
		{"NodeRoleNode", NodeRoleNode, "node"},
		{"Improper NodeRole", 25, "%!NodeRole(25)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.strval, tt.value.String())
		})
	}
}

func TestGetType(t *testing.T) {
	var tests = []struct {
		name      string
		resource  Resource
		err       bool
		expType   ResourceType
		expStrVal string
	}{
		{
			name:      "Helm resource with only chart and release set (OCI style)",
			resource:  Resource{Name: "oci-chart", Helm: HelmSpec{Chart: "oci://registry.example.com/charts/foo", Release: "foo"}},
			err:       false,
			expType:   ResourceTypeHelm,
			expStrVal: "helm",
		},
		{
			name: "Helm resource with repo based chart reference",
			resource: Resource{
				Name: "repo-chart",
				Helm: HelmSpec{
					Release: "foo",
					Repo:    "stable",
					Path:    "https://example.com/charts",
					Chart:   "stable/foo",
				},
			},
			err:       false,
			expType:   ResourceTypeHelm,
			expStrVal: "helm",
		},
		{
			name:      "Resource with no properties set",
			resource:  Resource{Name: "empty"},
			err:       true,
			expType:   ResourceTypeUnknown,
			expStrVal: "%!ResourceType(0)",
		},
		{
			name: "Resource with helm properties but missing chart",
			resource: Resource{
				Name: "incomplete-helm",
				Helm: HelmSpec{Release: "foo", Repo: "stable", Path: "https://example.com/charts"},
			},
			err:       true,
			expType:   ResourceTypeUnknown,
			expStrVal: "%!ResourceType(0)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resourceType, err := tt.resource.GetType()
			if tt.err {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expType, resourceType)
			assert.Equal(t, tt.expStrVal, resourceType.String())
		})
	}
}
