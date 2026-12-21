//ff:type feature=tangdown type=model
//ff:what System — named synchronous judgments followed by termination judgments
package ast

type System struct {
	Name         string   `json:"name"`
	MaxTicks     int      `json:"maxTicks"`
	Observations []Exec   `json:"observations,omitempty"`
	Actions      []Exec   `json:"actions,omitempty"`
	Cases        []string `json:"cases"`
	Stops        []string `json:"stops"`
	Line         int      `json:"line"`
}
