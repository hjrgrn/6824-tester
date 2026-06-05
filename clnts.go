package tester

import (
	"sync"
	"github.com/hjrgrn/6824-labrpc"
)

type end struct {
	name string
	end  *labrpc.ClientEnd
}

// Servers are named by ServerName() and clerks lazily make a
// per-clerk ClientEnd to a server.  Each clerk has a Clnt with a map
// of the allocated ends for this clerk.
type Clnt struct {
	mu   sync.Mutex
	net  *labrpc.Network
	ends map[string]end

	// if nil client can connect to all servers
	// if len(srvs) = 0, client cannot connect to any servers
	srvs []string
}
