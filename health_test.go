package percona_storage

import (
	"context"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql" // 注册 database/sql 的 "mysql" 驱动
	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestPerconaStorageHealth 连真实 MariaDB（Percona 完全兼容 MySQL 协议，本机没有
// 独立 Percona 实例时按矩阵约定复用 sl-mariadb）验证 HealthCheckable：
// 连得上返回 nil，连接池 Shutdown 之后必须报错，零值方言不得 panic。
func TestPerconaStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_PERCONA_DSN")
	if dsn == "" {
		dsn = "root:rootpass@tcp(127.0.0.1:13310)/storage_lock_test?parseTime=true"
	}
	ctx := context.Background()
	cm := storage.NewDsnConnectionManager("mysql", dsn)
	// PerconaStorageOptions 只有 SetTimeProvider，连接管理器与表名是本包内部字段，
	// 测试同包，直接赋值即可。
	opts := NewPerconaStorageOptions()
	opts.ConnectionManager = cm
	opts.TableName = "health_probe"
	s, err := NewPerconaStorage(ctx, opts)
	if err != nil {
		t.Skipf("Percona/MariaDB 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	// 连接池被 Shutdown 之后必须翻成不健康，否则编排层永远不重启这个实例。
	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	// 零值方言的嵌入指针是 nil，Health 不得 SIGSEGV（go-sql-based-storage v0.1.6 修）。
	var zero PerconaStorage
	assert.NotNil(t, zero.Health(ctx))
}
