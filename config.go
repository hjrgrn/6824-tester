package tester

import (
	crand "crypto/rand"
	"encoding/base64"
	"github.com/hjrgrn/6824-labrpc"
)

func Randstring(n int) string {
	b := make([]byte, 2*n)
	crand.Read(b)
	s := base64.URLEncoding.EncodeToString(b)
	return s[0:n]
}
