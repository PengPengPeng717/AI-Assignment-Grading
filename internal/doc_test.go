package internal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// 保留 testify 为直接依赖，供后续单元测试使用。
func TestTestifyLinked(t *testing.T) {
	require.True(t, true)
}
