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
