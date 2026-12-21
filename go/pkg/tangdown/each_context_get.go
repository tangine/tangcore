//ff:func feature=tangdown type=engine control=sequence
//ff:what Get — resolve local values before parent bindings
package tangdown

func (c *eachContext) Get(key string) (any, bool) {
	if v, ok := c.MapContext.Get(key); ok {
		return v, true
	}
	return c.parent.Get(key)
}
