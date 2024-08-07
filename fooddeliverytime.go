package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	foodMap := map[string]food{"burger": {15}, "chips": {10}, "nuggets": {12}}

	if food_item, ok := foodMap[order]; ok {
		return food_item.preptime
	}
	return 404
}
