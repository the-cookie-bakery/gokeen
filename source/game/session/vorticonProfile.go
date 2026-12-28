package session

func vorticonProfile(kind ActorKind, speed, jump float32, health int) Profile {
	return Profile{
		Kind: kind, Radius: 0.50, Height: 2.5, EyeHeight: 2.0,
		MoveSpeed: speed, Acceleration: 34, AirControl: 0.35, JumpSpeed: jump, Gravity: 26,
		AirDrag: 0.18, GroundFriction: 15, MaxMomentum: 20,
		Mass: 1.2, MaxHealth: health, HeadHeight: 2.0, HeadRadius: 0.38, RespawnTime: 3.0,
		ModelScale: 1.0, ModelOffsetY: 0, ModelOffsetZ: 0,
	}
}
