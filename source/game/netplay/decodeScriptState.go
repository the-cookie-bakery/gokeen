package netplay

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "bytes"
import "encoding/binary"
import "errors"

func decodeScriptState(rd *bytes.Reader, snap *session.Snapshot) error {

	var objective_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &objective_count); err == nil {
		if objective_count > maxSnapshotObjectives {
			return errors.New("invalid objective count")
		} else {

			snap.Objectives = make([]string, 0, objective_count)
			for i := 0; i < int(objective_count); i++ {

				objective, err := decodeSnapshotString(rd)
				if err == nil {
					snap.Objectives = append(snap.Objectives, objective)
				} else {
					return err
				}

			}

			var variable_count uint16
			if err := binary.Read(rd, binary.LittleEndian, &variable_count); err == nil {
				if variable_count > maxSnapshotVariables {
					return errors.New("invalid variable count")
				} else {

					snap.Variables = make([]session.ScriptVariableView, 0, variable_count)
					for i := 0; i < int(variable_count); i++ {

						entity_id, err := decodeSnapshotString(rd)
						if err == nil {

							name, err := decodeSnapshotString(rd)
							if err == nil {

								var value float32
								if err := binary.Read(rd, binary.LittleEndian, &value); err == nil {
									snap.Variables = append(snap.Variables, session.ScriptVariableView{Entity: entity_id, Name: name, Value: value})
								} else {
									return err
								}

							} else {
								return err
							}

						} else {
							return err
						}

					}

					var tag_count uint16
					if err := binary.Read(rd, binary.LittleEndian, &tag_count); err == nil {
						if tag_count > maxSnapshotTags {
							return errors.New("invalid tag count")
						} else {

							snap.Tags = make([]session.ScriptTagView, 0, tag_count)
							for i := 0; i < int(tag_count); i++ {

								entity_id, err := decodeSnapshotString(rd)
								if err == nil {

									tag, err := decodeSnapshotString(rd)
									if err == nil {
										snap.Tags = append(snap.Tags, session.ScriptTagView{Entity: entity_id, Tag: tag})
									} else {
										return err
									}

								} else {
									return err
								}

							}

							var timer_count uint16
							if err := binary.Read(rd, binary.LittleEndian, &timer_count); err == nil {
								if timer_count > maxSnapshotVariables {
									return errors.New("invalid timer count")
								} else {

									snap.Timers = make([]session.ScriptTimerView, 0, timer_count)
									for i := 0; i < int(timer_count); i++ {

										entity_id, err := decodeSnapshotString(rd)
										if err == nil {

											timer_id, err := decodeSnapshotString(rd)
											if err == nil {

												event_name, err := decodeSnapshotString(rd)
												if err == nil {

													var remaining, repeat float32
													if err := binary.Read(rd, binary.LittleEndian, &remaining); err == nil {
														if err := binary.Read(rd, binary.LittleEndian, &repeat); err == nil {

															args, err := decodeSnapshotBytes(rd)
															if err == nil {
																snap.Timers = append(snap.Timers, session.ScriptTimerView{
																	Entity: entity_id, ID: timer_id, Event: event_name,
																	Remaining: remaining, Repeat: repeat, ArgsJSON: args,
																})
															} else {
																return err
															}

														} else {
															return err
														}
													} else {
														return err
													}

												} else {
													return err
												}

											} else {
												return err
											}

										} else {
											return err
										}

									}

									var spawned_count uint16
									if err := binary.Read(rd, binary.LittleEndian, &spawned_count); err == nil {
										if spawned_count > maxSnapshotVariables {
											return errors.New("invalid spawned entity count")
										} else {

											snap.Spawned = make([]session.SpawnedEntityView, 0, spawned_count)
											for i := 0; i < int(spawned_count); i++ {

												source_id, err := decodeSnapshotString(rd)
												if err == nil {

													prefab, err := decodeSnapshotString(rd)
													if err == nil {

														var values [10]float32
														for j := range values {
															if err := binary.Read(rd, binary.LittleEndian, &values[j]); err != nil {

																return err
															}
														}
														properties, err := decodeSnapshotBytes(rd)
														if err == nil {

															transform := maths.Transform{
																Position: maths.V3(values[0], values[1], values[2]),
																Rotation: maths.Quat{W: values[3], X: values[4], Y: values[5], Z: values[6]},
																Scale:    maths.V3(values[7], values[8], values[9]),
															}
															snap.Spawned = append(snap.Spawned, session.SpawnedEntityView{
																SourceID: source_id, Prefab: prefab, Transform: transform, Properties: properties,
															})

														} else {
															return err
														}

													} else {
														return err
													}

												} else {
													return err
												}

											}

											return nil

										}
									} else {
										return err
									}

								}
							} else {
								return err
							}

						}
					} else {
						return err
					}

				}
			} else {
				return err
			}

		}
	} else {
		return err
	}

}
