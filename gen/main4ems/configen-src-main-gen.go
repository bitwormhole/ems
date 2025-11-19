package main4ems
import (
    pbc85cdb6f "github.com/bitwormhole/ems/app/web/controllers"
    pd1a916a20 "github.com/starter-go/libgin"
     "github.com/starter-go/application"
)

// type pbc85cdb6f.ExampleController in package:github.com/bitwormhole/ems/app/web/controllers
//
// id:com-bc85cdb6f8981a90-controllers-ExampleController
// class:class-d1a916a203352fd5d33eabc36896b42e-Controller
// alias:
// scope:singleton
//
type pbc85cdb6f8_controllers_ExampleController struct {
}

func (inst* pbc85cdb6f8_controllers_ExampleController) register(cr application.ComponentRegistry) error {
	r := cr.NewRegistration()
	r.ID = "com-bc85cdb6f8981a90-controllers-ExampleController"
	r.Classes = "class-d1a916a203352fd5d33eabc36896b42e-Controller"
	r.Aliases = ""
	r.Scope = "singleton"
	r.NewFunc = inst.new
	r.InjectFunc = inst.inject
	return r.Commit()
}

func (inst* pbc85cdb6f8_controllers_ExampleController) new() any {
    return &pbc85cdb6f.ExampleController{}
}

func (inst* pbc85cdb6f8_controllers_ExampleController) inject(injext application.InjectionExt, instance any) error {
	ie := injext
	com := instance.(*pbc85cdb6f.ExampleController)
	nop(ie, com)

	
    com.Sender = inst.getSender(ie)


    return nil
}


func (inst*pbc85cdb6f8_controllers_ExampleController) getSender(ie application.InjectionExt)pd1a916a20.Responder{
    return ie.GetComponent("#alias-d1a916a203352fd5d33eabc36896b42e-Responder").(pd1a916a20.Responder)
}


