package service

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

func Start(ctx context.Context, serviceName, host, port string, registerHandlersFunc func()) (context.Context, error) {
	registerHandlersFunc()
	ctx = startService(ctx, serviceName, host, port)
	return ctx, nil
}

func startService(ctx context.Context, serviceName, host, port string) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	var svr http.Server
	svr.Addr = host + ":" + port

	go func() {
		log.Println(svr.ListenAndServe())
		cancel()
	}()

	go func() {
		fmt.Println("%v started. Press any key to stop.\n", serviceName)
		var s string
		fmt.Scanln(&s)
		svr.Shutdown(ctx)
		cancel()
	}()
	return ctx
}
