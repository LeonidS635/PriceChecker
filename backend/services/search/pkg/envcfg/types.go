package envcfg

import "time"

type scalar interface {
	string | int | time.Duration
}

type list interface {
	[]string | []int | []time.Duration
}

type value interface {
	scalar | list
}
