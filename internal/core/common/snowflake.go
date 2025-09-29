package sake_core

import (
	"github.com/bwmarrin/snowflake"
)

const snowflakeEpoch = 1725872949999 // 2024-09-09 09:09:09.999Z

var SnowflakeNode *snowflake.Node

func InitSnowflake() error {
	snowflake.Epoch = snowflakeEpoch
	node, err := snowflake.NewNode(0)
	if err != nil {
		return err
	}
	SnowflakeNode = node
	return nil
}

func Snowflake() int64 {
	return SnowflakeNode.Generate().Int64()
}

func Timestamp(flake int64) int64 {
	flakeParsed := snowflake.ParseInt64(flake)
	return flakeParsed.Time()
}
