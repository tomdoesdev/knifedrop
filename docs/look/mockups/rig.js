// Marta's limb angles use the original drawing as their reference. The baker
// converts these directions into turns relative to the parent joint.
const direction = (dx, dy) => Math.atan2(dy, dx) * 180 / Math.PI
const REST_ANGLE = {
  thigh_b: direction(24, 62), shin_b: direction(-6, 56),
  thigh_a: direction(-8, 62), shin_a: direction(-12, 56),
  chest: 0,
  arm_a: direction(24, 40), fist_a: direction(56, -40),
  head: 0, scarf: 0,
  arm_b: direction(28, 42), fist_b: direction(44, -40),
}

// A pose is a place for the hips, how far the body and head lean, and where each limb points,
// in degrees. 0 is straight ahead, and 90 is down. Anything left out stays as it was drawn.
const POSES = {
  idle: {},
  breathe: { hips: [0, 3], chest: 1.5, head: -1, scarf: 4, arm_a: 64, fist_a: -31, arm_b: 60, fist_b: -38 },
  wind_up: { hips: [-16, 5], chest: -14, head: 9, arm_b: 128, fist_b: 12, arm_a: 40, fist_a: -52, thigh_a: 112, shin_a: 90, thigh_b: 58, shin_b: 106, scarf: 14 },
  punch: { hips: [34, 7], chest: 13, head: -8, arm_b: -12, fist_b: -8, arm_a: 104, fist_a: -36, thigh_a: 126, shin_a: 118, thigh_b: 46, shin_b: 94, scarf: 28 },
  block: { hips: [-8, 11], chest: 8, head: 9, arm_a: 20, fist_a: -78, arm_b: 16, fist_b: -104, thigh_a: 112, shin_a: 80, thigh_b: 54, shin_b: 112, scarf: -6 },
  hurt: { hips: [-24, 4], chest: -21, head: -15, arm_a: 118, fist_a: 62, arm_b: 44, fist_b: 4, thigh_a: 108, shin_a: 92, thigh_b: 76, shin_b: 82, scarf: -28 },
  tired: { hips: [0, 16], chest: 31, head: 13, arm_a: 74, fist_a: 88, arm_b: 72, fist_b: 80, thigh_a: 116, shin_a: 74, thigh_b: 52, shin_b: 116, scarf: -34 },
  step: { hips: [6, 1], chest: 5, head: -3, thigh_a: 60, shin_a: 98, thigh_b: 118, shin_b: 134, arm_a: 92, fist_a: -6, arm_b: 38, fist_b: -48, scarf: 16 },
}
const JOINTED = { shin_a: 'thigh_a', shin_b: 'thigh_b', fist_a: 'arm_a', fist_b: 'arm_b' }

// The head, chest and scarf already use rotation relative to their rest pose.
const turned = (pose, id) => pose[id] === undefined ? 0 : pose[id] - REST_ANGLE[id]
