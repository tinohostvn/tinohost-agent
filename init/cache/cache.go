package cache

import (
	"github.com/tinohost/tinohost-agent/global"
	cachedb "github.com/tinohost/tinohost-agent/init/cache/db"
)

func Init() {
	global.CACHE = cachedb.NewCacheDB()
}
