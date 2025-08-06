package sonyflake

import (
    "github.com/bwmarrin/snowflake"
)

var WorkId int64
var node *snowflake.Node

func nextId() (id string, err error) {
    if node == nil {
        node, err = snowflake.NewNode(WorkId)
        if err != nil {
            return
        }
    }
    return node.Generate().String(), nil
}

//
//  CreateNumber
//  @Description: 创建带前缀的唯一编号
//  @param prefix
//  @return no
//  @return err
//
func CreateNumber(prefix string) (no string, err error) {
    id, err := nextId()
    if err != nil {
        return no, err
    }
    return prefix + id, nil
}
