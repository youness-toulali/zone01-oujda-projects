// Empty file
package piscine

func StrLen(s string) int{
  Counter := 0
  for ch := 0; ch < len(s); ch++{
    if (s[ch] > 127){
        Counter++
    }
  }
  return len(s) - (Counter / 2)
}