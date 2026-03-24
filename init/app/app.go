package app

import (
	"github.com/tinohost/tinohost-agent/utils/docker"
)

func Init() {
	go func() {
		_ = docker.CreateDefaultDockerNetwork()
	}()
}
