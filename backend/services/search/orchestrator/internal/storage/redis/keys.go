package redis

func searchKey(searchID string) string {
	return "search:{" + searchID + "}:meta"
}

func resultsKey(searchID string) string {
	return "search:{" + searchID + "}:results"
}

func resultIndexKey(searchID string) string {
	return "search:{" + searchID + "}:result_index"
}
