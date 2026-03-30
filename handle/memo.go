package handle

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

func MemoAdd(ctx context.Context, c *app.RequestContext)        {}
func MemoList(ctx context.Context, c *app.RequestContext)       {}
func MemoListByWord(ctx context.Context, c *app.RequestContext) {}
func MemoSetup(ctx context.Context, c *app.RequestContext)      {}
func MemoSetdown(ctx context.Context, c *app.RequestContext)    {}
func MemoDelete(ctx context.Context, c *app.RequestContext)     {}
