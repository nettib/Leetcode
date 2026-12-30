import ("strconv"
        "strings"
        "math")

func countNicePairs(nums []int) int {
    reverseInteger := func (num int) int {
        numStr := strconv.Itoa(num)
        var digits []string

        for i := len(numStr) - 1; i >= 0; i-- {
            digits = append(digits, string(numStr[i]))
        }
        
        numStr = strings.Join(digits, "")

        num, err := strconv.Atoi(numStr)

        if err != nil {
            return -1
        }

        return num
    }
    track := make(map[int]int)
    count := 0

    for _, num := range nums {
        rev := reverseInteger(num)
        if val, ok := track[num - rev]; ok {
            count += val
        }

        track[num - rev] += 1
    }

    return (count) % ((int(math.Pow(10, 9))) + 7)
    
}

