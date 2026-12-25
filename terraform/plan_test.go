package terraform

import (
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPlanClient() *PlanClient {
	logger := logrus.New()
	logger.SetLevel(logrus.PanicLevel)
	return &PlanClient{Logger: logger}
}

func TestReadResourcesFromPlanNullResourceChanges(t *testing.T) {
	client := newTestPlanClient()

	require.NotPanics(t, func() {
		resources := client.readResourcesFromPlan(map[string]any{
			"resource_changes": nil,
		})
		assert.Empty(t, resources)
	})

	require.NotPanics(t, func() {
		resources := client.readResourcesFromPlan(map[string]any{})
		assert.Empty(t, resources)
	})
}

func TestReadResourcesFromPlanSkipsResourcesWithoutPlannedValues(t *testing.T) {
	client := newTestPlanClient()
	plan := map[string]any{
		"resource_changes": []any{
			map[string]any{
				"address": "azurerm_resource_group.deleted",
				"mode":    "managed",
				"type":    "azurerm_resource_group",
				"name":    "deleted",
				"change": map[string]any{
					"actions": []any{"delete"},
					"after":   nil,
				},
			},
			map[string]any{
				"address": "azurerm_resource_group.kept",
				"mode":    "managed",
				"type":    "azurerm_resource_group",
				"name":    "kept",
				"change": map[string]any{
					"actions": []any{"create"},
					"after": map[string]any{
						"name":     "kept",
						"location": "eastus",
					},
					"after_unknown": map[string]any{
						"id": true,
					},
				},
			},
		},
	}

	var resources []any
	require.NotPanics(t, func() {
		got := client.readResourcesFromPlan(plan)
		for _, r := range got {
			resources = append(resources, r)
		}
	})

	require.Len(t, resources, 1)
	resource := client.readResourcesFromPlan(plan)[0]
	assert.Equal(t, "azurerm_resource_group.kept", resource.Address)
	assert.Equal(t, "azurerm_resource_group", resource.Type)
	assert.Equal(t, "kept", resource.Name)
	assert.Equal(t, "eastus", resource.Properties["location"])
	assert.Equal(t, "azurerm_resource_group", resource.Properties["meta.type"])
	assert.Equal(t, "azurerm_resource_group.kept", resource.Properties["meta.address"])
	assert.Equal(t, map[string]any{"id": true}, resource.PropertiesCalculated)
}

func TestReadResourcesFromPlanNullAfterUnknown(t *testing.T) {
	client := newTestPlanClient()
	plan := map[string]any{
		"resource_changes": []any{
			map[string]any{
				"address": "azurerm_resource_group.main",
				"mode":    "managed",
				"type":    "azurerm_resource_group",
				"name":    "main",
				"change": map[string]any{
					"after": map[string]any{
						"name": "main",
					},
					"after_unknown": nil,
				},
			},
		},
	}

	require.NotPanics(t, func() {
		resources := client.readResourcesFromPlan(plan)
		require.Len(t, resources, 1)
		assert.Nil(t, resources[0].PropertiesCalculated)
	})
}
