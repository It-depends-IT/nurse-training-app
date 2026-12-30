package database

import (
	"backend/shared/metrics"
	"database/sql"

	"github.com/prometheus/client_golang/prometheus"
)

var replicaUp = prometheus.NewGauge(prometheus.GaugeOpts{
	Name: "nta_database_replica_up",
	Help: "1 while plain reads go to the read replica, 0 while they fall back to the primary. Absent when DATABASE_READ_HOST is not set.",
})

func setReplicaUp(up bool) {
	metrics.Register(replicaUp)
	if up {
		replicaUp.Set(1)
	} else {
		replicaUp.Set(0)
	}
}

func registerPool(db *sql.DB, name string) {
	metrics.RegisterDBStats(db, name)
}
