// Copyright 2021-2022 the Kubeapps contributors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	appRepov1 "github.com/vmware-tanzu/kubeapps/cmd/apprepository-controller/pkg/apis/apprepository/v1alpha1"
	"github.com/vmware-tanzu/kubeapps/cmd/kubeapps-apis/plugins/helm/packages/v1alpha1/utils"
	log "k8s.io/klog/v2"
)

// This cobra command was initially generated together with the cmd/root with the command
// cobra init --pkg-name github.com/vmware-tanzu/kubeapps/cmd/kubeapps-apis

func main() {
	client := utils.NewOCIClient("")
	err := client.Init(&appRepov1.AppRepository{}, nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.GetChart(&utils.ChartDetails{ChartName: "ad-hive", Version: "4.0.0-arenadata-1.0.0-1.6.0"}, "https://hub.adsw.io/ng/charts/ad-hive")
	if err != nil {
		log.Fatal(err)
	}
}
