package vo

import "github.com/bitwormhole/ems/app/data/dto"

type Examples struct {
	Base

	Items []*dto.Example `json:"examples"`
}
