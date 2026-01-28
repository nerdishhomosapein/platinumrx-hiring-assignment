package middleware

import (
	"net/http/pprof"

	"github.com/gin-gonic/gin"
)

// Pprof registers the pprof handlers on the provided router group.
// These endpoints are useful for profiling and debugging:
//   - /debug/pprof/          - Index page
//   - /debug/pprof/cmdline   - Command line invocation
//   - /debug/pprof/profile   - CPU profile
//   - /debug/pprof/symbol    - Symbol lookup
//   - /debug/pprof/trace     - Execution trace
//   - /debug/pprof/heap      - Heap profile
//   - /debug/pprof/goroutine - Goroutine profile
//   - /debug/pprof/block     - Block profile
//   - /debug/pprof/mutex     - Mutex profile
func Pprof(group *gin.RouterGroup) {
	group.GET("/pprof/", gin.WrapF(pprof.Index))
	group.GET("/pprof/cmdline", gin.WrapF(pprof.Cmdline))
	group.GET("/pprof/profile", gin.WrapF(pprof.Profile))
	group.GET("/pprof/symbol", gin.WrapF(pprof.Symbol))
	group.GET("/pprof/trace", gin.WrapF(pprof.Trace))

	// Specific profiles
	group.GET("/pprof/heap", gin.WrapH(pprof.Handler("heap")))
	group.GET("/pprof/goroutine", gin.WrapH(pprof.Handler("goroutine")))
	group.GET("/pprof/block", gin.WrapH(pprof.Handler("block")))
	group.GET("/pprof/mutex", gin.WrapH(pprof.Handler("mutex")))
	group.GET("/pprof/threadcreate", gin.WrapH(pprof.Handler("threadcreate")))
	group.GET("/pprof/allocs", gin.WrapH(pprof.Handler("allocs")))
}
