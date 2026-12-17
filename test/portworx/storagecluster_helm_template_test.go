package portworx_test

import (
	"path/filepath"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	test_utils "github.com/portworx/helm/test/utils"
	"github.com/stretchr/testify/require"
)

func TestStorageClusterHelmTemplate(t *testing.T) {

	t.Parallel()

	// Path to the helm chart we will test
	helmChartPath, err := filepath.Abs("../../charts/portworx/")
	// name of template that we want to test
	templateFileName := "storage-cluster.yaml"
	require.NoError(t, err)

	testCases := []struct {
		name             string
		helmOption       *helm.Options
		resultFileName   string
		expectedErrorMsg string
	}{
		{
			name:             "Failed: NoEtcdConfigurationProvided",
			expectedErrorMsg: "A valid ETCD url in the format etcd:http://<your-etcd-endpoint> is required.",
			helmOption: &helm.Options{SetValues: map[string]string{
				"internalKVDB": "false",
			}},
		},
		{
			name:           "TestAllComponentsEnabled",
			resultFileName: "storagecluster_all_compenents_enabled.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_all_components_enabled.yaml"},
			},
		},
		{
			name:           "TestDefaultChartValues",
			resultFileName: "storagecluster_with_default_values.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{"internalKVDB": "true"},
			},
		},
		{
			name:           "TestCustomRegistry",
			resultFileName: "storagecluster_custom_registry.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_custom_registry.yaml"},
			},
		},
		{
			name:           "TestExternalETCD",
			resultFileName: "storagecluster_external_etcd.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_external_etcd.yaml"},
			},
		},
		{
			name:           "TestCSITopologyEnabled",
			resultFileName: "storagecluster_csi_topology_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"csi.enabled":          "true",
					"csi.topology.enabled": "true",
				},
			},
		},
		{
			name:           "TestCSISnapshotControllerEnabled",
			resultFileName: "storagecluster_csi_Snapshot_Controller_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"csi.enabled":                   "true",
					"csi.installSnapshotController": "true",
				},
			},
		},
		{
			name:           "TestCSISeLinuxMountEnabled",
			resultFileName: "storagecluster_csi_selinxumount_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"csi.enabled":                   "true",
					"csi.installSnapshotController": "true",
					"csi.seLinuxMount":              "true",
				},
			},
		},
		{
			name:           "TestCSISeLinuxMountDisabled",
			resultFileName: "storagecluster_csi_selinxumount_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"csi.enabled":                   "true",
					"csi.installSnapshotController": "true",
					"csi.seLinuxMount":              "false",
				},
			},
		},
		{
			name:           "TestCSIDisabled",
			resultFileName: "storagecluster_csi_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"csi.enabled":                   "false",
					"csi.installSnapshotController": "true",
					"csi.topology.enabled":          "true",
				},
			},
		},
		{
			name:           "TestMonitoringWithAllValues",
			resultFileName: "storagecluster_monitoring.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_monitoring.yaml"},
			},
		},
		{
			name:           "TestMonitoringWithExportMatrixEnabled",
			resultFileName: "storagecluster_monitoring_enabled_exportmatrix.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"monitoring.prometheus.enabled":       "false",
					"monitoring.prometheus.exportMetrics": "true",
					"monitoring.telemetry":                "false",
				},
			},
		},
		{
			name:           "TestMonitoringConditionByDisablingAllComponents",
			resultFileName: "storagecluster_monitoring_disable_by_all_components_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"monitoring.prometheus.enabled":       "false",
					"monitoring.prometheus.exportMetrics": "false",
					"monitoring.telemetry.enabled":        "false",
				},
			},
		},
		{
			name:           "TestTelemetryEnabledMetricsCollectorDisabled",
			resultFileName: "storagecluster_telemetry_enabled_metrics_collector_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"monitoring.telemetry.enabled":                  "true",
					"monitoring.telemetry.metricsCollector.enabled": "false",
				},
			},
		},
		{
			name:           "TestMetricsCollectorWithCustomImage",
			resultFileName: "storagecluster_metrics_collector_custom_image.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"monitoring.telemetry.enabled":                  "true",
					"monitoring.telemetry.metricsCollector.enabled": "true",
					"monitoring.telemetry.metricsCollector.image":   "custom-registry/metrics-collector:v1.2.3",
				},
			},
		},
		{
			name:           "TestStork",
			resultFileName: "storagecluster_stork.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_stork.yaml"},
			},
		},
		{
			name:           "TestRestrictDataProtectionRBAC",
			resultFileName: "storagecluster_restrict_data_protection_rbac.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_restrict_data_protection_rbac.yaml"},
			},
		},
		{
			name:           "TestStorkUseWorkloadIdentityEnabledWithCreds",
			resultFileName: "storagecluster_stork_use_workload_identity.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_stork_use_workload_identity.yaml"},
			},
		},
		{
			name:           "TestStorkUseWorkloadIdentityEnabledWithGCP",
			resultFileName: "storagecluster_stork_use_workload_identity_gcp.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_stork_use_workload_identity_gcp.yaml"},
			},
		},
		{
			name:             "TestStorkUseWorkloadIdentityEnabledWithoutCredsFails",
			expectedErrorMsg: "stork.useWorkloadIdentity is set to true but no workload identity credentials are configured.",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"stork.enabled":             "true",
					"stork.useWorkloadIdentity": "true",
				},
			},
		},
		{
			name:           "TestStorkUseWorkloadIdentityDisabled",
			resultFileName: "storagecluster_stork_use_workload_identity_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"stork.enabled":             "true",
					"stork.useWorkloadIdentity": "false",
				},
			},
		},
		{
			name:             "TestStorkUseWorkloadIdentityWithStorkDisabledFails",
			expectedErrorMsg: "stork.useWorkloadIdentity is set to true but no workload identity credentials are configured.",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"stork.enabled":             "false",
					"stork.useWorkloadIdentity": "true",
				},
			},
		},
		{
			name:           "TestStorkSchedulerAllFields",
			resultFileName: "storagecluster_stork_scheduler.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_stork_scheduler.yaml"},
			},
		},
		{
			name:           "TestStorkSchedulerPartialZeroAndFalse",
			resultFileName: "storagecluster_stork_scheduler_partial.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_stork_scheduler_partial.yaml"},
			},
		},
		{
			name:           "TestVolumes",
			resultFileName: "storagecluster_volumes.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_volumes.yaml"},
			},
		},
		{
			name:           "TestPlacementNodeAffinity",
			resultFileName: "storagecluster_nodeAffinity.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_nodeAffinity.yaml"},
			},
		},
		{
			name:           "TestPlacementTolerations",
			resultFileName: "storagecluster_placement.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_placement.yaml"},
			},
		},
		{
			name:           "TestRuntimeOptions",
			resultFileName: "storagecluster_runtimeOptions.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"runtimeOptions": "num_io_threads=10",
					"internalKVDB":   "true",
				},
			},
		},
		{
			name:           "TestFeatureGates",
			resultFileName: "storagecluster_featureGates.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"featureGates": "CSI=true",
					"internalKVDB": "true",
				},
			},
		},
		{
			name:           "TestUpdateStrategyRollingUpdate",
			resultFileName: "storagecluster_updatestrategy_rollingupdate.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_updatestrategy_rollingupdate.yaml"},
			},
		},
		{
			name:           "TestUpdateStrategyRollingSmartUpdate",
			resultFileName: "storagecluster_updatestrategy_rollingupdate_smart.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_updatestrategy_rollingupdate_smart.yaml"},
			},
		},
		{
			name:           "TestUpdateStrategyRollingDisruptionNotSet",
			resultFileName: "storagecluster_updatestrategy_rollingupdate_disruption_not_set.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_updatestrategy_rollingupdate_disruption_not_set.yaml"},
			},
		},
		{
			name:           "TestUpdateStrategyOndelete",
			resultFileName: "storagecluster_updatestrategy_ondelete.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"updateStrategy.type":                 "OnDelete",
					"updateStrategy.autoUpdateComponents": "Once",
				},
			},
		},
		{
			name:           "TestUpdateStrategyWithInvalidType",
			resultFileName: "storagecluster_updatestrategy_invalid_type.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"updateStrategy.type":                 "Invalid",
					"updateStrategy.autoUpdateComponents": "None",
				},
			},
		},
		{
			name:           "TestSecurityEnabled",
			resultFileName: "storagecluster_security_enabled.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_security_enabled.yaml"},
			},
		},
		{
			name:           "TestSecurityDisabled",
			resultFileName: "storagecluster_with_default_values.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_security_disabled.yaml"},
			},
		},
		{
			name:           "TestPortworxContainerResources",
			resultFileName: "storagecluster_portworx_container_resources.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_portworx_container_resources.yaml"},
			},
		},
		{
			name:           "TestPriorityClass",
			resultFileName: "storagecluster_priority_class.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_priority_class.yaml"},
			},
		},
		{
			name:           "TestOcpDynamicPlugin",
			resultFileName: "storagecluster_ocp_dynamic_plugin.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_ocp_dynamic_plugin.yaml"},
			},
		},
		{
			name:           "TestPxfslibsUpdate",
			resultFileName: "storagecluster_pxfslibs_update.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_pxfslibs_update.yaml"},
			},
		},
		{
			name:           "TestCustomMetadata",
			resultFileName: "storagecluster_custom_metadata.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_custom_metadata.yaml"},
			},
		},
		{
			name:           "TestNodesConfiguration",
			resultFileName: "storagecluster_nodes_configuration.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_nodes_configuration.yaml"},
			},
		},
		{
			name:           "TestAutoPilot",
			resultFileName: "storagecluster_autopilot.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_autopilot.yaml"},
			},
		},
		{
			name:           "TestCloudStorage",
			resultFileName: "storagecluster_cloudstorage.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_cloudstorage.yaml"},
			},
		},
		{
			name:           "TestCloudStorageAKS",
			resultFileName: "storagecluster_cloudstorage_aks.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_cloudstorage_aks.yaml"},
			},
		},
		{
			name:           "TestCloudStorageAKSWithAzureWorkloadIdentity",
			resultFileName: "storagecluster_cloudstorage_aks_with_azure_workload_identity.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_cloudstorage_aks_with_azure_workload_identity.yaml"},
			},
		},
		{
			name:           "TestStorageSpecDevices",
			resultFileName: "storagecluster_storage_devices.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_storage_devices.yaml"},
			},
		},
		{
			name:           "TestStorageSpecWithUseAll",
			resultFileName: "storagecluster_storage_use_all.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_storage_use_all.yaml"},
			},
		},
		{
			name:           "TestStorageSpecWithUseAll",
			resultFileName: "storagecluster_storage_use_all.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_storage_use_partitions.yaml"},
			},
		},
		{
			name:           "TestStorageSpecWithUsePartitions",
			resultFileName: "storagecluster_storage_use_partitions.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_storage_use_partitions.yaml"},
			},
		},
		{
			name:           "TestNonDisruptiveUpgradeAndHealthChecksAnnotation",
			resultFileName: "storagecluster_non_disruptive_and_health_cheks_annotation.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"nonDisruptivek8sUpgrade": "true",
					"skipHealthChecks":        "true",
				},
			},
		},
		{
			name:           "TestInternalKvdbTlsEnabled",
			resultFileName: "storagecluster_internal_kvdb_tls_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":    "true",
					"internalKvdbTls": "true",
				},
			},
		},
		{
			name:           "TestCertManagerEnabled",
			resultFileName: "storagecluster_cert_manager_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":       "true",
					"installCertManager": "true",
				},
			},
		},
		{
			name:           "TestInternalKvdbTlsAndCertManagerEnabled",
			resultFileName: "storagecluster_internal_kvdb_tls_and_cert_manager.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":       "true",
					"internalKvdbTls":    "true",
					"installCertManager": "true",
				},
			},
		},
		{
			name:           "TestInternalKvdbTlsAndCertManagerDisabled",
			resultFileName: "storagecluster_internal_kvdb_tls_and_cert_manager_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":       "true",
					"internalKvdbTls":    "false",
					"installCertManager": "false",
				},
			},
		},
		{
			name:           "TestMigrateToKvdbTlsEnabled",
			resultFileName: "storagecluster_migrate_to_kvdb_tls_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":     "true",
					"internalKvdbTls":  "true",
					"migrateToKvdbTls": "true",
				},
			},
		},
		{
			name:             "TestMigrateToKvdbTlsWithoutInternalKvdbTls",
			expectedErrorMsg: "migrateToKvdbTls requires internalKvdbTls to be enabled. Please set internalKvdbTls to true.",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":     "true",
					"internalKvdbTls":  "false",
					"migrateToKvdbTls": "true",
				},
			},
		},
		{
			name:           "TestWorkloadIdentity",
			resultFileName: "storagecluster_with_workload_identity.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_with_workload_identity.yaml"},
			},
		},
		{
			name:           "TestWorkloadIdentityGCP",
			resultFileName: "storagecluster_workload_identity_gcp.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_workload_identity_gcp.yaml"},
			},
		},
		{
			name:           "TestWorkloadIdentityGCPEmptyConfigMap",
			resultFileName: "storagecluster_workload_identity_gcp_empty_configmap.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"internalKVDB":                              "true",
					"workloadIdentity.gcp.credentialsConfigMap": "",
				},
			},
		},
		{
			name:           "TestStorageClusterAnnotations",
			resultFileName: "storagecluster_annotations.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"clusterAnnotations": "foo=bar;portworx.io/test-annotation=test-val",
				},
			},
		},
		{
			name:           "TestImagePullPolicy",
			resultFileName: "storagecluster_imagepullpolicy.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"imagePullPolicy": "IfNotPresent",
				},
			},
		},
		{
			name:           "TestDeleteStrategyWithIgnoreVolumes",
			resultFileName: "storagecluster_deleteStrategy_with_ignorevolumes.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"deleteStrategy.type":          "UninstallAndWipe",
					"deleteStrategy.ignoreVolumes": "true",
				},
			},
		},
		{
			name:           "TestDeleteStrategy",
			resultFileName: "storagecluster_deleteStrategy.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"deleteStrategy.type": "UninstallAndWipe",
				},
			},
		},
		{
			name:           "TestKubeVirtStorageClasses",
			resultFileName: "storagecluster_kubevirt_storageclasses.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_kubevirt_storageclasses.yaml"},
			},
		},
		{
			name:           "TestTaintBasedSchedulingEnabled",
			resultFileName: "storagecluster_taint_based_scheduling_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{"taintBasedScheduling.enabled": "true"},
			},
		},
		{
			name:           "TestTaintBasedSchedulingDisabled",
			resultFileName: "storagecluster_taint_based_scheduling_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{"taintBasedScheduling": "false"},
			},
		},
		{
			name:           "TestClusterDiagsEnabled",
			resultFileName: "storagecluster_cluster_diags_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{"clusterDiags.enabled": "true"},
			},
		},
		{
			name:           "TestClusterDiagsDisabled",
			resultFileName: "storagecluster_cluster_diags_disabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{"clusterDiags.enabled": "false"},
			},
		},
		{
			name:           "TestClusterDiagsWithImage",
			resultFileName: "storagecluster_cluster_diags_with_image.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"clusterDiags.enabled": "true",
					"clusterDiags.image":   "portworx/px-diag:1.0.0",
				},
			},
		},
		{
			name:           "TestPurePlatform",
			resultFileName: "storagecluster_pure_platform.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_pure_platform.yaml"},
			},
		},
		{
			name:           "TestPurePlatformFusionOnly",
			resultFileName: "storagecluster_pure_platform_fusion_only.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_pure_platform_fusion_only.yaml"},
			},
		},
		{
			name:           "TestVKSEnabled",
			resultFileName: "storagecluster_vks_enabled.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"VKSInstall":   "true",
					"internalKVDB": "true",
				},
			},
		},
		{
			name:           "TestStoreV2InstallEnabled",
			resultFileName: "storagecluster_storev2_install.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"storeV2Install": "true",
					"internalKVDB":   "true",
				},
			},
		},
		{
			name:           "TestMigrateStoreV1ToV2Enabled",
			resultFileName: "storagecluster_migrate_storev1_to_v2.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"migrateStoreV1ToV2": "2026-09-29T04:11:13Z",
					"internalKVDB":       "true",
				},
			},
		},
		{
			name:           "TestMigrateStoreV1ToV2WithForceAck",
			resultFileName: "storagecluster_migrate_storev1_to_v2_force_ack.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"migrateStoreV1ToV2":         "2026-09-29T04:11:13Z",
					"migrateStoreV1ToV2ForceAck": "true",
					"internalKVDB":               "true",
				},
			},
		},
		{
			name:           "TestVKSWithStoreV2AndCloudStorage",
			resultFileName: "storagecluster_vks_full.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_vks_full.yaml"},
			},
		},
		{
			name:           "TestVKSWithExistingMiscArgs",
			resultFileName: "storagecluster_vks_with_misc_args.yaml",
			helmOption: &helm.Options{
				SetValues: map[string]string{
					"VKSInstall":     "true",
					"storeV2Install": "true",
					"miscArgs":       "--debug=true",
					"internalKVDB":   "true",
				},
			},
		},
		{
			name:           "TestPlatformAgent",
			resultFileName: "storagecluster_platform_agent.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_platform_agent.yaml"},
			},
		},
		{
			name:           "TestPlatformAgentDisabled",
			resultFileName: "storagecluster_platform_agent_disabled.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_platform_agent_disabled.yaml"},
			},
		},
		{
			name:           "TestPlatformAgentImageWithoutEnabled",
			resultFileName: "storagecluster_platform_agent_unset_enabled.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_platform_agent_unset_enabled.yaml"},
			},
		},
		{
			name:           "TestPlatformAgentMetricsProviderArgsEnvVolumes",
			resultFileName: "storagecluster_platform_agent_metrics_provider.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_platform_agent_metrics_provider.yaml"},
			},
		},
		{
			name:           "TestPlatformAgentMetricsProviderWithoutEnabled",
			resultFileName: "storagecluster_platform_agent_metrics_provider_only.yaml",
			helmOption: &helm.Options{
				ValuesFiles: []string{"./testValues/storagecluster_platform_agent_metrics_provider_only.yaml"},
			},
		},
	}

	for _, testCase := range testCases {

		testCase := testCase

		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			resultFilePath, err := filepath.Abs(filepath.Join("testspec/", testCase.resultFileName))
			require.NoError(t, err)
			test_utils.TestRenderedHelmTemplate(t, testCase.helmOption, helmChartPath, templateFileName, resultFilePath, testCase.expectedErrorMsg)
		})
	}
}
