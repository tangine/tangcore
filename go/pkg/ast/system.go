//ff:type feature=tango type=model
//ff:what System — named synchronous judgments followed by termination judgments
package ast

type System struct {
	Name     string   `json:"name"`
	MaxTicks int      `json:"maxTicks"`
	Cases    []string `json:"cases"`
	Stops    []string `json:"stops"`
	Line     int      `json:"line"`
}
