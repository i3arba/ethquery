package rpc

func (c *Client) quantity(method string, params ...any) (string, error) {
	result, err := c.Call(method, params...)
	if err != nil {
		return "", err
	}

	return ParseQuantity(result)
}

func (c *Client) BlockNumber() (string, error) {
	return c.quantity("eth_blockNumber")
}

func (c *Client) Balance(addr string) (string, error) {
	return c.quantity("eth_getBalance", addr, "latest")
}

func (c *Client) GasPrice() (string, error) {
	return c.quantity("eth_gasPrice")
}
