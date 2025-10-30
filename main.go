package main

import "falcon-fencing-poc/server"

func main() {
	srv := server.NewServer()
	server.Start(srv)
}
