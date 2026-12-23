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

// ClusterRestoreKind is the name of the type used to represent objects
// of type 'cluster_restore'.
const ClusterRestoreKind = api_v1.ClusterRestoreKind

// ClusterRestoreLinkKind is the name of the type used to represent links
// to objects of type 'cluster_restore'.
const ClusterRestoreLinkKind = api_v1.ClusterRestoreLinkKind

// ClusterRestoreNilKind is the name of the type used to nil references
// to objects of type 'cluster_restore'.
const ClusterRestoreNilKind = api_v1.ClusterRestoreNilKind

// ClusterRestore represents the values of the 'cluster_restore' type.
//
// Representation of a restore of the hosted control plane of a cluster.
//
// It is a per-cluster singleton sub-resource, so the identifier of the restore is the
// identifier of the cluster.
type ClusterRestore = api_v1.ClusterRestore

// ClusterRestoreListKind is the name of the type used to represent list of objects of
// type 'cluster_restore'.
const ClusterRestoreListKind = api_v1.ClusterRestoreListKind

// ClusterRestoreListLinkKind is the name of the type used to represent links to list
// of objects of type 'cluster_restore'.
const ClusterRestoreListLinkKind = api_v1.ClusterRestoreListLinkKind

// ClusterRestoreNilKind is the name of the type used to nil lists of objects of
// type 'cluster_restore'.
const ClusterRestoreListNilKind = api_v1.ClusterRestoreListNilKind

type ClusterRestoreList = api_v1.ClusterRestoreList
