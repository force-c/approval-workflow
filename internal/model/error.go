package model

import "errors"

// 统一定义库内可复用错误，避免各层散落重复字符串。
var (
	ErrInvalidArgument      = errors.New("workflow: invalid argument")
	ErrDefNotFound          = errors.New("workflow: def not found")
	ErrDefNoVersion         = errors.New("workflow: def has no active version")
	ErrDefDuplicated        = errors.New("workflow: def already exists")
	ErrStartNodeNotFound    = errors.New("workflow: start node not found")
	ErrNodeNotFound         = errors.New("workflow: node not found")
	ErrEdgeNotFound         = errors.New("workflow: edge not found")
	ErrTaskNotFound         = errors.New("workflow: task not found")
	ErrTaskNotPending       = errors.New("workflow: task is not pending")
	ErrTaskNotAllowed       = errors.New("workflow: task operator is not allowed")
	ErrTaskNotClaimable     = errors.New("workflow: task is not claimable")
	ErrTaskAlreadyClaimed   = errors.New("workflow: task already claimed")
	ErrInstanceNotFound     = errors.New("workflow: instance not found")
	ErrTenantRequired       = errors.New("workflow: tenant is required")
	ErrInvalidTenantScope   = errors.New("workflow: invalid tenant scope")
	ErrUnsupportedAssignee  = errors.New("workflow: unsupported assignee type")
	ErrNoMatchedEdge        = errors.New("workflow: no matched edge")
	ErrRejectTargetNotFound = errors.New("workflow: reject target not found")
	ErrDefGraphBroken       = errors.New("workflow: def graph is invalid")
)
