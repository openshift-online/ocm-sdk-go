/*
Copyright (c) 2020 Red Hat, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

  http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// IMPORTANT: This file has been generated automatically, refrain from modifying it manually as all
// your changes will be lost when the file is generated again.

package v1 // github.com/openshift-online/ocm-sdk-go/clustersmgmt/v1

import (
	api_v1 "github.com/openshift-online/ocm-api-model/clientapi/clustersmgmt/v1"
)

// ClusterRestoreState represents the values of the 'cluster_restore_state' enumerated type.
type ClusterRestoreState = api_v1.ClusterRestoreState

const (
	// The restore has been aborted.
	ClusterRestoreStateCancelled ClusterRestoreState = api_v1.ClusterRestoreStateCancelled
	// All the out-of-band restore steps have been verified as complete.
	ClusterRestoreStateCompleted ClusterRestoreState = api_v1.ClusterRestoreStateCompleted
	// The restore encountered an unrecoverable error.
	ClusterRestoreStateFailed ClusterRestoreState = api_v1.ClusterRestoreStateFailed
	// The cluster has been placed into maintenance and the restore setup steps are being executed.
	ClusterRestoreStateInProgress ClusterRestoreState = api_v1.ClusterRestoreStateInProgress
	// The restore has been created and the worker has not yet acted on it.
	ClusterRestoreStatePending ClusterRestoreState = api_v1.ClusterRestoreStatePending
)
