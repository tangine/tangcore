//ff:func feature=check type=util control=iteration dimension=1
//ff:what translatedKeyword — map a parsed heading or tick phase between the two grammars
package check

func translatedKeyword(word string) string {
	for _, pair := range [][2]string{{"Subject", "주제"}, {"See", "참조"}, {"Definitions", "정의"}, {"Rules", "규칙"}, {"Cases", "사안"}, {"Systems", "시스템"}, {"Provides", "업무"}, {"Internal", "내부"}, {"Observe", "관측"}, {"Judge", "판정"}, {"Act", "행동"}, {"Stop", "종료판정"}} {
		if word == pair[0] {
			return pair[1]
		}
		if word == pair[1] {
			return pair[0]
		}
	}
	return word
}
