package utils

import "fmt"

type Vector2D struct {
	X float64
	Y float64
}

func ZeroVector() Vector2D {
	return Vector2D{X: 0, Y: 0}
}

func (v *Vector2D) Add(other Vector2D) Vector2D {
	return Vector2D{
		X: v.X + other.X,
		Y: v.Y + other.Y,
	}
}

type Box struct {
	Initial Vector2D
	Final   Vector2D
}

func (point *Vector2D) IsInsideBox(box *Box) bool {
	return point.X >= box.Initial.X && point.X <= box.Final.X &&
		point.Y >= box.Initial.Y && point.Y <= box.Final.Y
}

func (b *Box) GetSubBox(relativeInitial Vector2D, relativeFinal Vector2D) (*Box, error) {
	relativeInitial = relativeInitial.Add(b.Initial)
	relativeFinal = relativeFinal.Add(b.Initial)
	if !relativeInitial.IsInsideBox(b) && !relativeFinal.IsInsideBox(b) {
		return nil, fmt.Errorf("sub-box coordinates are outside the original box: initial: %v, final: %v, original box: %v", relativeInitial, relativeFinal, b)
	}

	subBox := &Box{
		Initial: Vector2D{
			X: b.Initial.X + relativeInitial.X,
			Y: b.Initial.Y + relativeInitial.Y,
		},
		Final: Vector2D{
			X: b.Initial.X + relativeFinal.X,
			Y: b.Initial.Y + relativeFinal.Y,
		},
	}

	return subBox, nil
}

func (b *Box) Width() float64 {
	return b.Final.X - b.Initial.X
}

func (b *Box) Height() float64 {
	return b.Final.Y - b.Initial.Y
}

func (b *Box) IsTouching(other *Box) bool {
	return b.Initial.IsInsideBox(other) ||
		b.Final.IsInsideBox(other) ||
		other.Initial.IsInsideBox(b) ||
		other.Final.IsInsideBox(b)
}
