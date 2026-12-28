package netplay

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "bytes"
import "encoding/binary"
import "errors"

func DecodeSnapshot(data []byte) (token, ackSeq uint32, snap session.Snapshot, err error) {

	if (len(data) < 45 || bytes.Equal(data[0:4], snapshotMagic[:]) == false) == false {

		rd := bytes.NewReader(data[4:])
		read := func(v any) error { return binary.Read(rd, binary.LittleEndian, v) }
		if err := read(&token); err == nil {
			if err := read(&ackSeq); err == nil {
				if err := read(&snap.Tick); err == nil {
					if err := read(&snap.Time); err == nil {

						for i := 0; i < 3; i++ {

							var v int32
							if err := read(&v); err == nil {
								snap.Score[i] = int(v)
							} else {
								return 0, 0, snap, err
							}

						}
						var winner uint8
						if err := read(&winner); err == nil {

							snap.Winner = session.Team(winner)
							var count uint16
							if err := read(&count); err == nil {
								if count > 255 {
									return 0, 0, snap, errors.New("invalid actor count")
								} else {

									snap.Actors = make([]session.Actor, 0, count)
									for i := 0; i < int(count); i++ {

										var a session.Actor
										var id uint32
										var owner int16
										var max_health int16
										var kind, team, flags, charge, magazine uint8
										var loadout actorLoadout
										if err := read(&id); err == nil {
											if err := read(&kind); err == nil {
												if err := read(&team); err == nil {
													if err := read(&owner); err == nil {
														if err := read(&flags); err == nil {
															if err := read(&loadout); err == nil {
																if err := read(&max_health); err == nil {

																	var vals [16]float32
																	for j := range vals {
																		if err := read(&vals[j]); err != nil {
																			return 0, 0, snap, err
																		}
																	}
																	if err := read(&charge); err == nil {
																		if err := read(&magazine); err == nil {

																			var keys uint8
																			if err := read(&keys); err == nil {

																				var focus uint32
																				if err := read(&focus); err == nil {

																					a.Focus = session.ActorID(focus)
																					a.ID = session.ActorID(id)
																					a.Kind = session.ActorKind(kind)
																					a.Team = session.Team(team)
																					a.Owner = int(owner)
																					a.Alive = flags&1 != 0
																					a.Grounded = flags&2 != 0
																					a.Reloading = flags&4 != 0
																					a.ChargeHit = flags&8 != 0
																					a.PogoEnabled = flags&16 != 0
																					a.HasGun = flags&32 != 0
																					a.Health = int(loadout.Health)
																					a.Ammo, a.Boosted = int(loadout.Ammo), loadout.Boosted
																					a.JumpHeld = loadout.JumpHeld
																					a.Dodge = loadout.Dodge
																					a.Effect = loadout.Effect
																					a.SpecialActive = flags&64 != 0
																					a.SpecialHeld = flags&128 != 0
																					a.MaxHealth = int(max_health)
																					a.Position = maths.V3(vals[0], vals[1], vals[2])
																					a.Velocity = maths.V3(vals[3], vals[4], vals[5])
																					a.Yaw = vals[6]
																					a.Pitch = vals[7]
																					a.ChargeTimer = vals[8]
																					a.ReloadTimer = vals[9]
																					a.RespawnTimer = vals[10]
																					a.SpawnProtection = vals[11]
																					a.HitFlash = vals[12]
																					a.BounceTime, a.BoostBuffer = vals[13], vals[14]
																					a.AlertTimer = vals[15]
																					a.Charge = session.ChargeState(charge)
																					a.Magazine = int(magazine)
																					a.Keys = keys
																					if a.Kind == session.KindKeen {

																						a.Weapon.ReloadTime = 1.25
																						a.Weapon.Magazine = 24

																					}
																					snap.Actors = append(snap.Actors, a)

																				} else {
																					return 0, 0, snap, err
																				}

																			} else {
																				return 0, 0, snap, err
																			}

																		} else {
																			return 0, 0, snap, err
																		}
																	} else {
																		return 0, 0, snap, err
																	}

																} else {
																	return 0, 0, snap, err
																}
															} else {
																return 0, 0, snap, err
															}
														} else {
															return 0, 0, snap, err
														}
													} else {
														return 0, 0, snap, err
													}
												} else {
													return 0, 0, snap, err
												}
											} else {
												return 0, 0, snap, err
											}
										} else {
											return 0, 0, snap, err
										}

									}
									var elev_count uint16
									if err := read(&elev_count); err == nil {
										if elev_count > 255 {
											return 0, 0, snap, errors.New("invalid elevator count")
										} else {

											snap.Elevators = make([]session.ElevatorView, 0, elev_count)
											for i := 0; i < int(elev_count); i++ {

												var vals [9]float32
												for j := range vals {
													if err := read(&vals[j]); err != nil {
														return 0, 0, snap, err
													}
												}
												var state uint8
												if err := read(&state); err == nil {
													snap.Elevators = append(snap.Elevators, session.ElevatorView{
														Point:    maths.V3(vals[0], vals[1], vals[2]),
														Velocity: maths.V3(vals[3], vals[4], vals[5]),
														Size:     maths.V3(vals[6], vals[7], vals[8]),
														State:    state,
													})
												} else {
													return 0, 0, snap, err
												}

											}
											var keydoor_count uint16
											if err := read(&keydoor_count); err == nil {

												if keydoor_count > 255 {
													return 0, 0, snap, errors.New("invalid key door count")
												}
												snap.KeyDoors = make([]session.KeyDoorView, 0, keydoor_count)
												for i := 0; i < int(keydoor_count); i++ {

													id, err := decodeSnapshotString(rd)
													if err == nil {

														var flags uint8
														if err := read(&flags); err == nil {
															snap.KeyDoors = append(snap.KeyDoors, session.KeyDoorView{ID: id, Open: flags&1 != 0})
														} else {
															return 0, 0, snap, err
														}

													} else {
														return 0, 0, snap, err
													}

												}

											} else {
												return 0, 0, snap, err
											}
											var pickup_count uint16
											if err := read(&pickup_count); err == nil {

												if pickup_count > 255 {
													return 0, 0, snap, errors.New("invalid pickup count")
												}
												snap.Pickups = make([]session.PickupView, 0, pickup_count)
												for i := 0; i < int(pickup_count); i++ {

													id, err := decodeSnapshotString(rd)
													if err == nil {

														var flags uint8
														if err := read(&flags); err == nil {
															snap.Pickups = append(snap.Pickups, session.PickupView{ID: id, Collected: flags&1 != 0})
														} else {
															return 0, 0, snap, err
														}

													} else {
														return 0, 0, snap, err
													}

												}

											} else {
												return 0, 0, snap, err
											}
											if err := decodeScriptState(rd, &snap); err == nil {

												var ev_count uint16
												if err := read(&ev_count); err == nil {
													if ev_count > 64 {
														return 0, 0, snap, errors.New("invalid event count")
													} else {

														snap.Events = make([]session.Event, 0, ev_count)
														for i := 0; i < int(ev_count); i++ {

															var code uint8
															var actor, target uint32
															var slot int16
															var team, flags uint8
															var amount, score int32
															if err := read(&code); err == nil {
																if err := read(&actor); err == nil {
																	if err := read(&target); err == nil {
																		if err := read(&slot); err == nil {
																			if err := read(&team); err == nil {
																				if err := read(&amount); err == nil {
																					if err := read(&flags); err == nil {
																						if err := read(&score); err == nil {

																							ev := session.Event{
																								Type: codeEventTypes[code], Actor: session.ActorID(actor), Target: session.ActorID(target),
																								Slot: int(slot), Team: session.Team(team), Amount: int(amount), Headshot: flags&1 != 0, Score: int(score),
																							}
																							if ev.Type == "" {
																								continue
																							}
																							if ev.Type == session.EventScript {

																								name, err := decodeSnapshotString(rd)
																								if err == nil {
																									ev.Name = name
																								} else {
																									return 0, 0, snap, err
																								}

																							}
																							vec_count := eventVectorCount(ev.Type)
																							if vec_count > 0 {

																								var vals [12]float32
																								for j := 0; j < vec_count; j++ {
																									if err := read(&vals[j]); err != nil {
																										return 0, 0, snap, err
																									}
																								}
																								switch ev.Type {

																								case session.EventShot, session.EventShotBeam:
																									ev.Origin = maths.V3(vals[0], vals[1], vals[2])
																									ev.Direction = maths.V3(vals[3], vals[4], vals[5])
																									ev.Point = maths.V3(vals[6], vals[7], vals[8])
																									ev.Normal = maths.V3(vals[9], vals[10], vals[11])

																								case session.EventYorpAttack, session.EventVorticonSpit, session.EventPlasma, session.EventPlasmaImpact:
																									ev.Origin = maths.V3(vals[0], vals[1], vals[2])
																									ev.Direction = maths.V3(vals[3], vals[4], vals[5])
																									ev.Point = maths.V3(vals[6], vals[7], vals[8])

																								default:
																									ev.Point = maths.V3(vals[0], vals[1], vals[2])
																									ev.Direction = maths.V3(vals[3], vals[4], vals[5])

																								}

																							}
																							snap.Events = append(snap.Events, ev)

																						} else {
																							return 0, 0, snap, err
																						}
																					} else {
																						return 0, 0, snap, err
																					}
																				} else {
																					return 0, 0, snap, err
																				}
																			} else {
																				return 0, 0, snap, err
																			}
																		} else {
																			return 0, 0, snap, err
																		}
																	} else {
																		return 0, 0, snap, err
																	}
																} else {
																	return 0, 0, snap, err
																}
															} else {
																return 0, 0, snap, err
															}

														}
														return token, ackSeq, snap, nil

													}
												} else {
													return 0, 0, snap, err
												}

											} else {
												return 0, 0, snap, err
											}

										}
									} else {
										return 0, 0, snap, err
									}

								}
							} else {
								return 0, 0, snap, err
							}

						} else {
							return 0, 0, snap, err
						}

					} else {
						return 0, 0, snap, err
					}
				} else {
					return 0, 0, snap, err
				}
			} else {
				return 0, 0, snap, err
			}
		} else {
			return 0, 0, snap, err
		}

	} else {
		return 0, 0, snap, errors.New("invalid snapshot packet")
	}

}
