package piscine

func Rot14(s string) string {
    result := ""
    for _, r := range s {
        if r >= 'a' && r <= 'z' {
            // Rotate lowercase letters
            result += string(rune(((int(r) - int('a') + 14) % 26) + int('a')))
        } else if r >= 'A' && r <= 'Z' {
            // Rotate uppercase letters
            result += string(rune(((int(r) - int('A') + 14) % 26) + int('A')))
        } else {
            // Leave non-letters unchanged
            result += string(r)
        }
    }
    return result
}