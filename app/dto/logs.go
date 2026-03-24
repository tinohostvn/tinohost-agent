package dto

import (
	"github.com/tinohost/tinohost-agent/app/model"
)

type SearchTaskLogReq struct {
	Status string `json:"status"`
	Type   string `json:"type"`
	PageInfo
}

type TaskDTO struct {
	model.Task
}
