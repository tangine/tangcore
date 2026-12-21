//ff:type feature=tangdown type=model
//ff:what Iteration — list and local item binding for each or a case quantifier
package ast

type Iteration struct {
	Mode string `json:"mode"`
	List string `json:"list"`
	Item string `json:"item"`
	Line int    `json:"line"`
}
