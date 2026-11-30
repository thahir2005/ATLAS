package database

import "atlas.local/control-plane/pkg/databasefencing"

type FencingStore = databasefencing.FencingStore

var (
	ErrStaleFencingToken = databasefencing.ErrStaleFencingToken
	ErrTokenRegression   = databasefencing.ErrTokenRegression
	NewFencingStore      = databasefencing.NewFencingStore
)
