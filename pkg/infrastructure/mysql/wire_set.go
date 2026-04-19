package mysql

import "github.com/google/wire"

// MySQLSet wires GORM open; migrations use RunMigrations(dsn, dir) from the composition root.
var MySQLSet = wire.NewSet(
	Open,
)
