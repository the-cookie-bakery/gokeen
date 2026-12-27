package netplay

import "bytes"
import "encoding/binary"
import "errors"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

const (
	maxSnapshotObjectives = 64
	maxSnapshotVariables  = 256
	maxSnapshotTags       = 256
	maxSnapshotString     = 255
)

func encodeSnapshotString(buf *bytes.Buffer, text string) error {
	if len(text) > maxSnapshotString {

		return errors.New("snapshot string too long")
	}

	if err := buf.WriteByte(byte(len(text))); err != nil {

		return err
	}

	_, err := buf.WriteString(text)
	return err
}

func decodeSnapshotString(rd *bytes.Reader) (string, error) {
	length, err := rd.ReadByte()
	if err != nil {

		return "", err
	}

	if length == 0 {

		return "", nil
	}

	data := make([]byte, int(length))
	if _, err := rd.Read(data); err != nil {

		return "", err
	}

	return string(data), nil
}

func encodeScriptState(buf *bytes.Buffer, snap session.Snapshot) error {
	if len(snap.Objectives) > maxSnapshotObjectives {

		return errors.New("too many objectives in snapshot")
	}

	if len(snap.Variables) > maxSnapshotVariables {

		return errors.New("too many variables in snapshot")
	}

	if len(snap.Tags) > maxSnapshotTags {

		return errors.New("too many tags in snapshot")
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Objectives))); err != nil {

		return err
	}

	for _, objective := range snap.Objectives {
		if err := encodeSnapshotString(buf, objective); err != nil {

			return err
		}
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Variables))); err != nil {

		return err
	}

	for _, variable := range snap.Variables {
		if err := encodeSnapshotString(buf, variable.Entity); err != nil {

			return err
		}

		if err := encodeSnapshotString(buf, variable.Name); err != nil {

			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, variable.Value); err != nil {

			return err
		}
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Tags))); err != nil {

		return err
	}

	for _, tag := range snap.Tags {
		if err := encodeSnapshotString(buf, tag.Entity); err != nil {

			return err
		}

		if err := encodeSnapshotString(buf, tag.Tag); err != nil {

			return err
		}
	}

	if len(snap.Timers) > maxSnapshotVariables {

		return errors.New("too many timers in snapshot")
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Timers))); err != nil {

		return err
	}

	for _, timer := range snap.Timers {
		if err := encodeSnapshotString(buf, timer.Entity); err != nil {

			return err
		}
		if err := encodeSnapshotString(buf, timer.ID); err != nil {

			return err
		}
		if err := encodeSnapshotString(buf, timer.Event); err != nil {

			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, timer.Remaining); err != nil {

			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, timer.Repeat); err != nil {

			return err
		}
		if err := encodeSnapshotBytes(buf, timer.ArgsJSON); err != nil {

			return err
		}
	}

	if len(snap.Spawned) > maxSnapshotVariables {

		return errors.New("too many spawned entities in snapshot")
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(snap.Spawned))); err != nil {

		return err
	}

	for _, spawned := range snap.Spawned {
		if err := encodeSnapshotString(buf, spawned.SourceID); err != nil {

			return err
		}
		if err := encodeSnapshotString(buf, spawned.Prefab); err != nil {

			return err
		}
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
	}

	return nil
}

func decodeScriptState(rd *bytes.Reader, snap *session.Snapshot) error {
	var objective_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &objective_count); err != nil {

		return err
	}

	if objective_count > maxSnapshotObjectives {

		return errors.New("invalid objective count")
	}

	snap.Objectives = make([]string, 0, objective_count)
	for i := 0; i < int(objective_count); i++ {
		objective, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}

		snap.Objectives = append(snap.Objectives, objective)
	}

	var variable_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &variable_count); err != nil {

		return err
	}

	if variable_count > maxSnapshotVariables {

		return errors.New("invalid variable count")
	}

	snap.Variables = make([]session.ScriptVariableView, 0, variable_count)
	for i := 0; i < int(variable_count); i++ {
		entity_id, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}

		name, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}

		var value float32
		if err := binary.Read(rd, binary.LittleEndian, &value); err != nil {

			return err
		}

		snap.Variables = append(snap.Variables, session.ScriptVariableView{Entity: entity_id, Name: name, Value: value})
	}

	var tag_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &tag_count); err != nil {

		return err
	}

	if tag_count > maxSnapshotTags {

		return errors.New("invalid tag count")
	}

	snap.Tags = make([]session.ScriptTagView, 0, tag_count)
	for i := 0; i < int(tag_count); i++ {
		entity_id, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}

		tag, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}

		snap.Tags = append(snap.Tags, session.ScriptTagView{Entity: entity_id, Tag: tag})
	}

	var timer_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &timer_count); err != nil {

		return err
	}

	if timer_count > maxSnapshotVariables {

		return errors.New("invalid timer count")
	}

	snap.Timers = make([]session.ScriptTimerView, 0, timer_count)
	for i := 0; i < int(timer_count); i++ {
		entity_id, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}
		timer_id, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}
		event_name, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}
		var remaining, repeat float32
		if err := binary.Read(rd, binary.LittleEndian, &remaining); err != nil {

			return err
		}
		if err := binary.Read(rd, binary.LittleEndian, &repeat); err != nil {

			return err
		}
		args, err := decodeSnapshotBytes(rd)
		if err != nil {

			return err
		}
		snap.Timers = append(snap.Timers, session.ScriptTimerView{
			Entity: entity_id, ID: timer_id, Event: event_name,
			Remaining: remaining, Repeat: repeat, ArgsJSON: args,
		})
	}

	var spawned_count uint16
	if err := binary.Read(rd, binary.LittleEndian, &spawned_count); err != nil {

		return err
	}

	if spawned_count > maxSnapshotVariables {

		return errors.New("invalid spawned entity count")
	}

	snap.Spawned = make([]session.SpawnedEntityView, 0, spawned_count)
	for i := 0; i < int(spawned_count); i++ {
		source_id, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}
		prefab, err := decodeSnapshotString(rd)
		if err != nil {

			return err
		}
		var values [10]float32
		for j := range values {
			if err := binary.Read(rd, binary.LittleEndian, &values[j]); err != nil {

				return err
			}
		}
		properties, err := decodeSnapshotBytes(rd)
		if err != nil {

			return err
		}
		transform := maths.Transform{
			Position: maths.V3(values[0], values[1], values[2]),
			Rotation: maths.Quat{W: values[3], X: values[4], Y: values[5], Z: values[6]},
			Scale:    maths.V3(values[7], values[8], values[9]),
		}
		snap.Spawned = append(snap.Spawned, session.SpawnedEntityView{
			SourceID: source_id, Prefab: prefab, Transform: transform, Properties: properties,
		})
	}

	return nil
}

func encodeSnapshotBytes(buf *bytes.Buffer, data []byte) error {
	if len(data) > 4096 {

		return errors.New("snapshot data too large")
	}

	if err := binary.Write(buf, binary.LittleEndian, uint16(len(data))); err != nil {

		return err
	}

	_, err := buf.Write(data)
	return err
}

func decodeSnapshotBytes(rd *bytes.Reader) ([]byte, error) {
	var length uint16
	if err := binary.Read(rd, binary.LittleEndian, &length); err != nil {

		return nil, err
	}

	if length == 0 {

		return nil, nil
	}

	data := make([]byte, int(length))
	if _, err := rd.Read(data); err != nil {

		return nil, err
	}

	return data, nil
}
