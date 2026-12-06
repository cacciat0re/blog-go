// 一次性清理脚本：删除开发期验证 tags 写入留下的测试文章，并把被
// upsert 覆盖的标签名还原。跑完即删，不属于项目代码。
package main

import (
	"fmt"
	"log"

	"gitlab.arorms.cn/arorms/applications/blog/internal/config"
	"gitlab.arorms.cn/arorms/applications/blog/internal/repository"
)

func main() {
	cfg, err := config.Load("config.yml")
	if err != nil {
		log.Fatal(err)
	}
	db, err := repository.Connect(cfg.DB)
	if err != nil {
		log.Fatal(err)
	}

	res := db.Exec("DELETE FROM articles WHERE slug = 'tags-roundtrip-test'")
	if res.Error != nil {
		log.Fatal(res.Error)
	}
	fmt.Println("deleted articles:", res.RowsAffected)

	res = db.Exec("UPDATE tags SET name = 'Go' WHERE slug = 'go' AND name != 'Go'")
	if res.Error != nil {
		log.Fatal(res.Error)
	}
	fmt.Println("restored tag names:", res.RowsAffected)
}
