package main

import (
	"math"
	"testing"

	maths "gokeen/engine/mathematics"
)

func TestViewmodelSpringsSettleAfterKick(t *testing.T) {
	vm := newViewmodelState()
	in := viewmodelInput{yaw: 0, pitch: 0, alive: true, grounded: true, reloadTime: 1.4}
	vm.Update(1.0/60.0, in)
	vm.Kick()
	peakBack, peakPitch := float32(0), float32(0)
	for i := 0; i < 180; i++ {
		vm.Update(1.0/60.0, in)
		if vm.kickBack.x > peakBack {
			peakBack = vm.kickBack.x
		}
		if vm.kickPitch.x > peakPitch {
			peakPitch = vm.kickPitch.x
		}
	}
	if peakBack <= 0 || peakPitch <= 0 {
		t.Fatalf("recoil did not move gun: back=%f pitch=%f", peakBack, peakPitch)
	}
	if math.Abs(float64(vm.kickBack.x)) > 0.02 || math.Abs(float64(vm.kickPitch.x)) > 0.02 {
		t.Fatalf("recoil spring did not settle: back=%f pitch=%f", vm.kickBack.x, vm.kickPitch.x)
	}
}

func TestViewmodelTransformAndReload(t *testing.T) {
	vm := newViewmodelState()
	in := viewmodelInput{yaw: 0, pitch: 0, alive: true, grounded: true}
	vm.Update(1.0/60.0, in)
	eye := maths.V3(0, 1, 5)
	aim := maths.V3(0, 0, -1)
	right := maths.V3(1, 0, 0)
	up := maths.V3(0, 1, 0)
	base := vm.Transform(eye, aim, right, up)
	// Reloading should visibly drop and tilt the weapon.
	in.reloading = true
	in.reloadTimer = 0.7
	in.reloadTime = 1.4
	for i := 0; i < 20; i++ {
		vm.Update(1.0/60.0, in)
	}
	reload := vm.Transform(eye, aim, right, up)
	if base == reload {
		t.Fatal("reload did not change viewmodel transform")
	}
	if vm.reloadDrop < 0.5 {
		t.Fatalf("reload envelope too small: %f", vm.reloadDrop)
	}
	// Landing dip should decay back to rest.
	vm.OnLand(1)
	if vm.dip.v >= 0 {
		t.Fatalf("landing did not trigger downward dip: %f", vm.dip.v)
	}
	in.reloading = false
	for i := 0; i < 240; i++ {
		vm.Update(1.0/60.0, in)
	}
	if math.Abs(float64(vm.dip.x)) > 0.05 {
		t.Fatalf("landing dip did not settle: %f", vm.dip.x)
	}
}
