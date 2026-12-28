package netplay

import "gokeen/game/session"
import "bytes"
import "encoding/binary"
import "fmt"

// EncodeSnapshot packs the full authoritative actor state, the last processed
// input sequence for this client, and recent gameplay events into one compact
// UDP datagram. 11 arena actors plus a few events stay below a typical
// Ethernet MTU.
func EncodeSnapshot(token, ack_seq uint32, snap session.Snapshot) ([]byte, error) {

	buf := &bytes.Buffer{}
	buf.Write(snapshotMagic[:])
	write := func(v any) error { return binary.Write(buf, binary.LittleEndian, v) }
	if err := write(token); err == nil {
		if err := write(ack_seq); err == nil {
			if err := write(snap.Tick); err == nil {
				if err := write(snap.Time); err == nil {

					for i := 0; i < 3; i++ {
						if err := write(int32(snap.Score[i])); err != nil {
							return nil, err
						}
					}
					if err := write(uint8(snap.Winner)); err == nil {
						if len(snap.Actors) > 255 {
							return nil, fmt.Errorf("netplay.EncodeSnapshot: Too many actors: %d", len(snap.Actors))
						} else {
							if err := write(uint16(len(snap.Actors))); err == nil {

								for _, a := range snap.Actors {

									if err := write(uint32(a.ID)); err == nil {

										buf.WriteByte(uint8(a.Kind))
										buf.WriteByte(uint8(a.Team))
										if err := write(int16(a.Owner)); err == nil {

											var flags uint8
											if a.Alive == true {
												flags |= 1
											}
											if a.Grounded == true {
												flags |= 2
											}
											if a.Reloading == true {
												flags |= 4
											}
											if a.ChargeHit == true {
												flags |= 8
											}
											if a.PogoEnabled == true {
												flags |= 16
											}
											if a.HasGun == true {
												flags |= 32
											}
											if a.SpecialActive == true {
												flags |= 64
											}
											if a.SpecialHeld == true {
												flags |= 128
											}
											buf.WriteByte(flags)
											if err := write(actorLoadout{Effect: a.Effect, Dodge: a.Dodge, Boosted: a.Boosted, JumpHeld: a.JumpHeld, Ammo: int32(a.Ammo), Health: int16(a.Health)}); err == nil {
												if err := write(int16(a.MaxHealth)); err == nil {

													for _, v := range []float32{
														a.Position.X, a.Position.Y, a.Position.Z,
														a.Velocity.X, a.Velocity.Y, a.Velocity.Z,
														a.Yaw, a.Pitch, a.ChargeTimer,
														a.ReloadTimer, a.RespawnTimer, a.SpawnProtection, a.HitFlash,
														a.BounceTime, a.BoostBuffer, a.AlertTimer,
													} {
														if err := write(v); err != nil {
															return nil, err
														}
													}
													buf.WriteByte(uint8(a.Charge))
													buf.WriteByte(uint8(a.Magazine))
													buf.WriteByte(a.Keys)
													if err := write(uint32(a.Focus)); err != nil {
														return nil, err
													}

												} else {
													return nil, err
												}
											} else {
												return nil, err
											}

										} else {
											return nil, err
										}

									} else {
										return nil, err
									}

								}
								if len(snap.Elevators) > 255 {
									return nil, fmt.Errorf("netplay.EncodeSnapshot: Too many elevators: %d", len(snap.Elevators))
								} else {
									if err := write(uint16(len(snap.Elevators))); err == nil {

										for _, e := range snap.Elevators {

											for _, v := range []float32{
												e.Point.X, e.Point.Y, e.Point.Z,
												e.Velocity.X, e.Velocity.Y, e.Velocity.Z,
												e.Size.X, e.Size.Y, e.Size.Z,
											} {
												if err := write(v); err != nil {
													return nil, err
												}
											}
											buf.WriteByte(e.State)

										}
										if len(snap.KeyDoors) > 255 || len(snap.Pickups) > 255 {
											return nil, fmt.Errorf("netplay.EncodeSnapshot: Too many keycard objects")
										} else if err := write(uint16(len(snap.KeyDoors))); err == nil {

											for _, kd := range snap.KeyDoors {

												if err := encodeSnapshotString(buf, kd.ID); err == nil {

													var flags uint8
													if kd.Open == true {
														flags = 1
													}
													buf.WriteByte(flags)

												} else {
													return nil, err
												}

											}
											if err := write(uint16(len(snap.Pickups))); err == nil {

												for _, pickup := range snap.Pickups {

													if err := encodeSnapshotString(buf, pickup.ID); err == nil {

														var flags uint8
														if pickup.Collected == true {
															flags = 1
														}
														buf.WriteByte(flags)

													} else {
														return nil, err
													}

												}

											} else {
												return nil, err
											}

										} else {
											return nil, err
										}
										if err := encodeScriptState(buf, snap); err == nil {

											events := snap.Events
											if len(events) > 12 {
												events = events[len(events)-12:]
											}
											if err := write(uint16(len(events))); err == nil {

												for _, ev := range events {

													code, ok := eventTypeCodes[ev.Type]
													if ok == false {
														code = 0
													}
													buf.WriteByte(code)
													if err := write(uint32(ev.Actor)); err == nil {
														if err := write(uint32(ev.Target)); err == nil {
															if err := write(int16(ev.Slot)); err == nil {

																buf.WriteByte(uint8(ev.Team))
																if err := write(int32(ev.Amount)); err == nil {

																	var flags uint8
																	if ev.Headshot == true {
																		flags |= 1
																	}
																	buf.WriteByte(flags)
																	if err := write(int32(ev.Score)); err == nil {

																		if ev.Type == session.EventScript {
																			if err := encodeSnapshotString(buf, ev.Name); err != nil {
																				return nil, err
																			}
																		}
																		vec_count := eventVectorCount(ev.Type)
																		if vec_count > 0 {

																			all := [12]float32{
																				ev.Origin.X, ev.Origin.Y, ev.Origin.Z,
																				ev.Direction.X, ev.Direction.Y, ev.Direction.Z,
																				ev.Point.X, ev.Point.Y, ev.Point.Z,
																				ev.Normal.X, ev.Normal.Y, ev.Normal.Z,
																			}
																			// Origins only exist for the first three slots; pack compactly per event type.
																			var vals []float32
																			switch ev.Type {

																			case session.EventShot, session.EventShotBeam:
																				vals = all[:12]

																			case session.EventYorpAttack, session.EventVorticonSpit, session.EventPlasma, session.EventPlasmaImpact:
																				vals = append(vals, all[0:6]...)
																				vals = append(vals, all[6:9]...)

																			default:
																				vals = append(vals, all[6:9]...)
																				vals = append(vals, all[3:6]...)

																			}
																			for _, v := range vals[:vec_count] {
																				if err := write(v); err != nil {
																					return nil, err
																				}
																			}

																		}

																	} else {
																		return nil, err
																	}

																} else {
																	return nil, err
																}

															} else {
																return nil, err
															}
														} else {
															return nil, err
														}
													} else {
														return nil, err
													}

												}
												return buf.Bytes(), nil

											} else {
												return nil, err
											}

										} else {
											return nil, err
										}

									} else {
										return nil, err
									}
								}

							} else {
								return nil, err
							}
						}
					} else {
						return nil, err
					}

				} else {
					return nil, err
				}
			} else {
				return nil, err
			}
		} else {
			return nil, err
		}
	} else {
		return nil, err
	}

}
