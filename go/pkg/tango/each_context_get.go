//ff:func feature=tango type=engine control=sequence
//ff:what Get — resolve local values before parent bindings
package tango

func (c *eachContext) Get(key string) (any, bool) {
	if v, ok := c.MapContext.Get(key); ok {
		return v, true
	}
	return c.parent.Get(key)
}
