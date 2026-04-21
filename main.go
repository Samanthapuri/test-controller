/*
Copyright 2022-Present Couchbase, Inc.

Use of this software is governed by the Business Source License included in
the file licenses/BSL-Couchbase.txt.  As of the Change Date specified in that
file, in accordance with the Business Source License, use of this software will
be governed by the Apache License, Version 2.0, included in the file
licenses/APL2.txt.
*/

package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	// "github.com/couchbase/couchbase-operator/pkg/apis"
	// "github.com/couchbase/couchbase-operator/pkg/chaos"
	// "github.com/couchbase/couchbase-operator/pkg/cluster"
	// "github.com/couchbase/couchbase-operator/pkg/controller"
	// "github.com/couchbase/couchbase-operator/pkg/logging"
	// "github.com/couchbase/couchbase-operator/pkg/metrics"
	// "github.com/couchbase/couchbase-operator/pkg/revision"
	// "github.com/couchbase/couchbase-operator/pkg/version"

	"github.com/Samanthapuri/test-controller/apis"
	"github.com/Samanthapuri/test-controller/controller"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"

	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/manager/signals"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

// create controller from initialised config.
func main() {

	mgr, err := manager.New(cfg, manager.Options{
		Cache: cache.Options{
			DefaultNamespaces: map[string]cache.Config{
				namespace: {LabelSelector: labels.Everything(), FieldSelector: fields.Everything()},
			},
		},
		Metrics: server.Options{
			BindAddress: fmt.Sprintf("%s:%d", "0.0.0.0", "8081"),
		},
		LeaderElection:          true,
		LeaderElectionNamespace: "test",
		LeaderElectionID:        "test-operator",
	})
	if err != nil {
		os.Exit(1)
	}

	if err := apis.AddToScheme(mgr.GetScheme()); err != nil {
		os.Exit(1)
	}

	if err := controller.AddToManager(mgr, 2); err != nil {
		os.Exit(1)
	}

	// Report as ready when we have the lock and done initialization.
	http.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	go func() { _ = http.ListenAndServe("8080", nil) }()

	if err := mgr.Start(signals.SetupSignalHandler()); err != nil {
		os.Exit(1)
	}
}

func parseDuration(durationString string) time.Duration {
	duration, err := time.ParseDuration(durationString)
	if err != nil {
		os.Exit(1)
	}

	return duration
}
