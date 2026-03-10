package wuid

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/bwmarrin/snowflake"
)

var (
	node *snowflake.Node
	once sync.Once
)

// Init 初始化 snowflake 节点。
// 此函数是线程安全的，且只会在第一次调用时执行初始化逻辑。
// startTime: ID 生成的起始时间，格式为 "2006-01-02"。
// machineID: 当前机器的唯一标识 ID。
func Init(startTime string, machineID int64) (err error) {
	once.Do(func() {
		var st time.Time
		st, err = time.Parse("2006-01-02", startTime)
		if err != nil {
			return
		}
		snowflake.Epoch = st.UnixNano() / 1000000
		node, err = snowflake.NewNode(machineID)
	})
	return
}

// GenID 生成一个全局唯一的 snowflake ID。
// 在调用此函数前，必须先成功调用 Init 函数。
func GenID() string {
	if node == nil {
		panic("snowflake node not initialized, please call wuid.Init() first")
	}
	return node.Generate().String()
}

func CombineId(aid, bid string) string {
	ids := []string{aid, bid}

	sort.Slice(ids, func(i, j int) bool {
		a, _ := strconv.ParseUint(ids[i], 10, 64)
		b, _ := strconv.ParseUint(ids[j], 10, 64)
		return a < b
	})

	return fmt.Sprintf("%s_%s", ids[0], ids[1])
}
