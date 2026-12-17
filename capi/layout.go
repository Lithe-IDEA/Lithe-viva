//go:build darwin || linux || windows

package capi

import (
	"math"
	"unsafe"

	"github.com/vivaui/viva/base"
	"github.com/vivaui/viva/ui"
)

// layoutValues is one validated VivaLayoutArgs copied into host memory. A set
// mask bit means the matching field was supplied by the plugin; an unset bit
// leaves the element's default untouched, which is what keeps an explicit zero
// different from an absent field.
type layoutValues struct {
	mask      uint32
	width     float32
	height    float32
	minWidth  float32
	maxWidth  float32
	minH      float32
	maxH      float32
	basis     float32
	grow      float32
	shrink    float32
	gap       float32
	padTop    float32
	padRight  float32
	padBottom float32
	padLeft   float32
	items     base.Align
	justify   base.Align
	self      base.Align
	clip      bool
}

const (
	maxLayoutExtent = 1000000
	maxLayoutGrow   = 1000
	maxLayoutSpace  = 10000
)

// apiLayout validates a grouped VivaLayoutArgs and records it for the next
// element declared in the current scope. All layout properties cross the
// boundary in one call, and the element's declaration consumes the group.
func apiLayout(ctx uint64, argsPtr unsafe.Pointer, callerThread int64) int32 {
	s, code := lookupScope(ctx)
	if code != statusOK {
		stats.rejectedStale.Add(1)
		return code
	}
	if code = s.check(callerThread); code != statusOK {
		return code
	}
	layout, code := readLayoutArgs(argsPtr)
	if code != statusOK {
		stats.rejectedInvalid.Add(1)
		return code
	}
	if layout.mask == 0 {
		return statusOK
	}
	if s.hasPendingLayout {
		stats.rejectedInvalid.Add(1)
		return statusInvalidArg
	}
	s.pendingLayout = layout
	s.hasPendingLayout = true
	stats.layout.Add(1)
	return statusOK
}

// layoutContextLive reports whether ctx names a live layout callback context;
// the custom layout line fills this in.
func layoutContextLive(ctx uint64) bool { return false }

// readLayoutArgs validates the struct size, the mask and every field the mask
// names. Fields the mask leaves clear are never read, so a plugin may leave
// them uninitialised.
func readLayoutArgs(ptr unsafe.Pointer) (layoutValues, int32) {
	var l layoutValues
	if ptr == nil {
		return l, statusInvalidArg
	}
	size := *(*uint32)(ptr)
	if size < abiSizeVivaLayoutArgs || size > maxArgsSize {
		return l, statusInvalidArg
	}
	mask := *(*uint32)(unsafe.Add(ptr, abiOffsetVivaLayoutArgsMask))
	if mask&^layoutMaskAll != 0 {
		return l, statusInvalidArg
	}
	l.mask = mask
	floatField := func(offset uint32) float32 {
		return math.Float32frombits(*(*uint32)(unsafe.Add(ptr, offset)))
	}
	uintField := func(offset uint32) uint32 {
		return *(*uint32)(unsafe.Add(ptr, offset))
	}
	checkExtent := func(bit uint32, offset uint32) (float32, bool) {
		if mask&bit == 0 {
			return 0, true
		}
		v := floatField(offset)
		if !finiteInRange(v, 0, maxLayoutExtent) {
			return 0, false
		}
		return v, true
	}
	checkSpace := func(bit uint32, offset uint32) (float32, bool) {
		if mask&bit == 0 {
			return 0, true
		}
		v := floatField(offset)
		if !finiteInRange(v, 0, maxLayoutSpace) {
			return 0, false
		}
		return v, true
	}
	checkGrow := func(bit uint32, offset uint32) (float32, bool) {
		if mask&bit == 0 {
			return 0, true
		}
		v := floatField(offset)
		if !finiteInRange(v, 0, maxLayoutGrow) {
			return 0, false
		}
		return v, true
	}
	var ok bool
	if l.width, ok = checkExtent(layoutMaskWidth, abiOffsetVivaLayoutArgsWidth); !ok {
		return l, statusInvalidArg
	}
	if l.height, ok = checkExtent(layoutMaskHeight, abiOffsetVivaLayoutArgsHeight); !ok {
		return l, statusInvalidArg
	}
	if l.minWidth, ok = checkExtent(layoutMaskMinWidth, abiOffsetVivaLayoutArgsMinWidth); !ok {
		return l, statusInvalidArg
	}
	if l.maxWidth, ok = checkExtent(layoutMaskMaxWidth, abiOffsetVivaLayoutArgsMaxWidth); !ok {
		return l, statusInvalidArg
	}
	if l.minH, ok = checkExtent(layoutMaskMinHeight, abiOffsetVivaLayoutArgsMinHeight); !ok {
		return l, statusInvalidArg
	}
	if l.maxH, ok = checkExtent(layoutMaskMaxHeight, abiOffsetVivaLayoutArgsMaxHeight); !ok {
		return l, statusInvalidArg
	}
	if l.basis, ok = checkExtent(layoutMaskBasis, abiOffsetVivaLayoutArgsBasis); !ok {
		return l, statusInvalidArg
	}
	if l.grow, ok = checkGrow(layoutMaskGrow, abiOffsetVivaLayoutArgsGrow); !ok {
		return l, statusInvalidArg
	}
	if l.shrink, ok = checkGrow(layoutMaskShrink, abiOffsetVivaLayoutArgsShrink); !ok {
		return l, statusInvalidArg
	}
	if l.gap, ok = checkSpace(layoutMaskGap, abiOffsetVivaLayoutArgsGap); !ok {
		return l, statusInvalidArg
	}
	if l.padTop, ok = checkSpace(layoutMaskPadTop, abiOffsetVivaLayoutArgsPadTop); !ok {
		return l, statusInvalidArg
	}
	if l.padRight, ok = checkSpace(layoutMaskPadRight, abiOffsetVivaLayoutArgsPadRight); !ok {
		return l, statusInvalidArg
	}
	if l.padBottom, ok = checkSpace(layoutMaskPadBottom, abiOffsetVivaLayoutArgsPadBottom); !ok {
		return l, statusInvalidArg
	}
	if l.padLeft, ok = checkSpace(layoutMaskPadLeft, abiOffsetVivaLayoutArgsPadLeft); !ok {
		return l, statusInvalidArg
	}
	if mask&layoutMaskItems != 0 {
		v := uintField(abiOffsetVivaLayoutArgsItems)
		if v > uint32(base.Stretch) {
			return l, statusInvalidArg
		}
		l.items = base.Align(v)
	}
	if mask&layoutMaskJustify != 0 {
		v := uintField(abiOffsetVivaLayoutArgsJustify)
		if v > uint32(base.Between) || base.Align(v) == base.Baseline || base.Align(v) == base.Stretch {
			return l, statusInvalidArg
		}
		l.justify = base.Align(v)
	}
	if mask&layoutMaskSelf != 0 {
		v := uintField(abiOffsetVivaLayoutArgsSelf)
		if v > uint32(base.Stretch) || base.Align(v) == base.Baseline {
			return l, statusInvalidArg
		}
		l.self = base.Align(v)
	}
	if mask&layoutMaskClip != 0 {
		v := uintField(abiOffsetVivaLayoutArgsClip)
		if v > 1 {
			return l, statusInvalidArg
		}
		l.clip = v == 1
	}
	return l, statusOK
}

// applyLayout applies the masked fields to one element. Only the methods the
// mask names are called, so an explicit zero reaches Viva as a set value while
// an absent field keeps the element's default.
func applyLayout(box ui.Box, l layoutValues) ui.Box {
	if l.mask&layoutMaskWidth != 0 {
		box = box.Width(l.width)
	}
	if l.mask&layoutMaskHeight != 0 {
		box = box.Height(l.height)
	}
	if l.mask&layoutMaskMinWidth != 0 {
		box = box.MinWidth(l.minWidth)
	}
	if l.mask&layoutMaskMaxWidth != 0 {
		box = box.MaxWidth(l.maxWidth)
	}
	if l.mask&layoutMaskMinHeight != 0 {
		box = box.MinHeight(l.minH)
	}
	if l.mask&layoutMaskMaxHeight != 0 {
		box = box.MaxHeight(l.maxH)
	}
	if l.mask&layoutMaskBasis != 0 {
		box = box.Basis(l.basis)
	}
	if l.mask&layoutMaskGrow != 0 {
		box = box.Grow(l.grow)
	}
	if l.mask&layoutMaskShrink != 0 {
		box = box.Shrink(l.shrink)
	}
	if l.mask&layoutMaskGap != 0 {
		box = box.Gap(l.gap)
	}
	if l.mask&layoutMaskPadTop != 0 {
		box = box.PadTop(l.padTop)
	}
	if l.mask&layoutMaskPadRight != 0 {
		box = box.PadRight(l.padRight)
	}
	if l.mask&layoutMaskPadBottom != 0 {
		box = box.PadBottom(l.padBottom)
	}
	if l.mask&layoutMaskPadLeft != 0 {
		box = box.PadLeft(l.padLeft)
	}
	if l.mask&layoutMaskItems != 0 {
		box = box.Items(l.items)
	}
	if l.mask&layoutMaskJustify != 0 {
		box = box.Justify(l.justify)
	}
	if l.mask&layoutMaskSelf != 0 {
		box = box.Self(l.self)
	}
	if l.mask&layoutMaskClip != 0 && l.clip {
		box = box.Clip()
	}
	return box
}
