package pokecache

type Cache struct {
	cacheData map[string][]byte
}

func NewCache() Cache {
	return Cache{
		cacheData: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.cacheData[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	value, ok := c.cacheData[key]
	if !ok {
		return nil, false
	}
	return value, true
}
