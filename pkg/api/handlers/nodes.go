package handlers

import "github.com/kartikx04/dvpn/pkg/node"

func RegisterNodeHandler() {
	var req node.NodeRegisterRequest
	var resp node.NodeRegisterResponse
	_ = req
	_ = resp
}

func UpdateNodeStatusHandler() {
	var req node.NodeStatusUpdate
	_ = req
}
