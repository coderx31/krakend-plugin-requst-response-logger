package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"request_response_logger/log"
	"time"
)

var pluginName = "request_response_logger"

var HandlerRegister = registerer(pluginName)

type registerer string

func (r registerer) RegisterHandlers(
	f func(
		name string,
		handler func(context.Context, map[string]interface{}, http.Handler) (http.Handler, error),
	),
) {
	f(string(r), r.registerHandlers)
}

func (r registerer) registerHandlers(
	_ context.Context,
	extra map[string]interface{},
	next http.Handler,
) (http.Handler, error) {

	rawCfg, ok := extra[pluginName].(map[string]interface{})
	if !ok {
		return next, errors.New("request_response_logger configurations not found")
	}

	logger := log.NewLogger(rawCfg)
	logger.Info("[request_response_logger] plugin initialized with config:", fmt.Sprintf("%+v", rawCfg))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		logLine := fmt.Sprintf("method: %s, route: %s, path: %s, status: %d, latency: %d, client_ip: %s, user_agent: %s",
			r.Method, r.RequestURI, r.URL, r.Response.StatusCode, time.Since(start), r.RemoteAddr, r.Response.Request.UserAgent())

		logger.Info(logLine)

	}), nil

}
