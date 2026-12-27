package netplay

import "gokeen/game/session"
import "bytes"
import "encoding/binary"
import "errors"

func encodeScriptState(buf *bytes.Buffer, snap session.Snapshot) error {

	if len(snap.Objectives) > maxSnapshotObjectives {
		return errors.New("too many objectives in snapshot")
	} else {
		if len(snap.Variables) > maxSnapshotVariables {
			return errors.New("too many variables in snapshot")
		} else {
			if len(snap.Tags) > maxSnapshotTags {
				return errors.New("too many tags in snapshot")
			} else {
				if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Objectives))); err == nil {

					for _, objective := range snap.Objectives {
						if err := encodeSnapshotString(buf, objective); err != nil {

							return err
						}
					}

					if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Variables))); err == nil {

						for _, variable := range snap.Variables {

							if err := encodeSnapshotString(buf, variable.Entity); err == nil {
								if err := encodeSnapshotString(buf, variable.Name); err == nil {
									if err := binary.Write(buf, binary.LittleEndian, variable.Value); err != nil {
										return err
									}
								} else {
									return err
								}
							} else {
								return err
							}

						}

						if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Tags))); err == nil {

							for _, tag := range snap.Tags {

								if err := encodeSnapshotString(buf, tag.Entity); err == nil {
									if err := encodeSnapshotString(buf, tag.Tag); err != nil {
										return err
									}
								} else {
									return err
								}

							}

							if len(snap.Timers) > maxSnapshotVariables {
								return errors.New("too many timers in snapshot")
							} else {
								if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Timers))); err == nil {

									for _, timer := range snap.Timers {

										if err := encodeSnapshotString(buf, timer.Entity); err == nil {
											if err := encodeSnapshotString(buf, timer.ID); err == nil {
												if err := encodeSnapshotString(buf, timer.Event); err == nil {
													if err := binary.Write(buf, binary.LittleEndian, timer.Remaining); err == nil {
														if err := binary.Write(buf, binary.LittleEndian, timer.Repeat); err == nil {
															if err := encodeSnapshotBytes(buf, timer.ArgsJSON); err != nil {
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

									if len(snap.Spawned) > maxSnapshotVariables {
										return errors.New("too many spawned entities in snapshot")
									} else {
										if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Spawned))); err == nil {

											for _, spawned := range snap.Spawned {

												if err := encodeSnapshotString(buf, spawned.SourceID); err == nil {
													if err := encodeSnapshotString(buf, spawned.Prefab); err == nil {

														for _, value := range []float32{
															spawned.Transform.Position.X, spawned.Transform.Position.Y, spawned.Transform.Position.Z,
															spawned.Transform.Rotation.W, spawned.Transform.Rotation.X, spawned.Transform.Rotation.Y, spawned.Transform.Rotation.Z,
															spawned.Transform.Scale.X, spawned.Transform.Scale.Y, spawned.Transform.Scale.Z,
														} {
															if err := binary.Write(buf, binary.LittleEndian, value); err != nil {

																return err
															}
														}
														if err := encodeSnapshotBytes(buf, spawned.Properties); err != nil {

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

					} else {
						return err
					}

				} else {
					return err
				}
			}
		}
	}

}
