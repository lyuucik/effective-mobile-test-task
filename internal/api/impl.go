package api

import (
	"net/http"
)

// ensure that we've conformed to the `ServerInterface` with a compile-time check
var _ ServerInterface = (*Server)(nil)

type Server struct {
	ServerInterfaceWrapper
}

func NewServer() *Server {
	return &Server{}
}

// (GET /GetInfo)
func (Server) GetInfo(w http.ResponseWriter, r *http.Request, params GetInfoParams) {
	w.Write([]byte("hello world " + params.Song))
}
