package test4ems
import (
    p9b1f36cac "github.com/bitwormhole/ems/src/test/golang/unittestcases"
     "github.com/starter-go/application"
)

// type p9b1f36cac.ExampleCase in package:github.com/bitwormhole/ems/src/test/golang/unittestcases
//
// id:com-9b1f36cac780dc4f-unittestcases-ExampleCase
// class:
// alias:
// scope:singleton
//
type p9b1f36cac7_unittestcases_ExampleCase struct {
}

func (inst* p9b1f36cac7_unittestcases_ExampleCase) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-9b1f36cac780dc4f-unittestcases-ExampleCase"
	r.Classes = ""
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* p9b1f36cac7_unittestcases_ExampleCase) new() any {
    return &p9b1f36cac.ExampleCase{}
}

func (inst* p9b1f36cac7_unittestcases_ExampleCase) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*p9b1f36cac.ExampleCase)
	nop(ie, com)

	


    return nil
}


