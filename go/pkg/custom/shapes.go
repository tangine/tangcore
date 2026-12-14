//ff:type feature=custom type=model
//ff:what shapes — rule·do 시그니처 꼴(매개변수->결과 타입 열쇠)과 종류. rule (float64, any)(옛 (bool, any)는 deprecated, 다음 정리 때 제거), do error. value (any, error)는 없다
package custom

// shapes maps a signature key (typeKeys of the parameters, "->", typeKeys
// of the results) to its function kind, as toulmin.KindOf does. A rule
// returns (float64, any); the older (bool, any) is deprecated (the engine
// still takes it) and goes at the next cleanup. A
// do returns error. The deprecated value form (any, error) is no kind.
var shapes = map[string]Kind{
	"toulmin.Context,toulmin.Backing->float64,any": KindRule,
	"toulmin.Context,toulmin.Backing->bool,any":    KindRule, // deprecated, removed at the next cleanup
	"toulmin.Context,toulmin.Backing->error":       KindDo,
}
