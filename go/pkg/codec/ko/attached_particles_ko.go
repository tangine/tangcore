//ff:type feature=tangdown type=model
//ff:what attachedParticlesKo — particles peeled off a bare word when written flush after a non-Hangul character
package ko

// attachedParticlesKo lists, longest first, the particles tokenizeKo peels
// off the end of a bare word written flush after a non-Hangul character
// (`650과`, `VIP와`, `0.5의`) — the spec's 붙여 쓴 조사 rule. After a Hangul
// syllable the ending stays part of the word (`서울과`, `다음을`, `기준으로`).
var attachedParticlesKo = []string{"으로", "이면", "에서", "은", "는", "이", "가", "을", "를", "와", "과", "로", "면", "의", "에", "도"}
