package api

import (
	"sync/atomic"

	"github.com/d-darac/chirpy/internal/database"
)

type ApiConfig struct {
	Host           string
	Port           int
	FilepathRoot   string
	DbURL          string
	FileserverHits atomic.Int32
	Db             *database.Queries
	Platform       string
	JWTSecret      string
	PolkaKey       string
}
