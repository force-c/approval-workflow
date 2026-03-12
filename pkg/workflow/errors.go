package workflow

import "github.com/force-gc/approval-workflow/internal/model"

var (
	ErrInvalidArgument      = model.ErrInvalidArgument
	ErrDefNotFound          = model.ErrDefNotFound
	ErrDefNoVersion         = model.ErrDefNoVersion
	ErrDefDuplicated        = model.ErrDefDuplicated
	ErrStartNodeNotFound    = model.ErrStartNodeNotFound
	ErrNodeNotFound         = model.ErrNodeNotFound
	ErrEdgeNotFound         = model.ErrEdgeNotFound
	ErrTaskNotFound         = model.ErrTaskNotFound
	ErrTaskNotPending       = model.ErrTaskNotPending
	ErrInstanceNotFound     = model.ErrInstanceNotFound
	ErrUnsupportedAssignee  = model.ErrUnsupportedAssignee
	ErrNoMatchedEdge        = model.ErrNoMatchedEdge
	ErrRejectTargetNotFound = model.ErrRejectTargetNotFound
	ErrDefGraphBroken       = model.ErrDefGraphBroken
)
