// Package picture makes editor PNGs and packaged art yield identical
// premultiplied pixels at every scale. Only the client uploads them.
package picture

import (
	"compress/zlib"
	"encoding/binary"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"io"
	"io/fs"
)

// Background is the width where the renderer takes over filtering.
const Background = 2000

// Read accepts both development PNGs and packaged textures. Development
// projects never need to rebuild a cache before trying a new drawing.
func Read(files fs.FS, name string) ([]*image.RGBA, error) {
	file, err := files.Open(name + ".rgba")
	if errors.Is(err, fs.ErrNotExist) {
		return source(files, name+".png")
	}
	if err != nil {
		return nil, err
	}
	sizes, err := unpack(file)
	return sizes, errors.Join(err, file.Close())
}

func source(files fs.FS, name string) ([]*image.RGBA, error) {
	file, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	from, err := png.Decode(file)
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, err
	}
	img := premultiply(from)
	return shrunk(img), nil
}

// premultiply takes ownership of the decoder's pixels. PNGs normally
// arrive in one of these two four-byte formats. Reuse that buffer even
// when alpha needs converting, saving a full-size copy per background.
func premultiply(from image.Image) *image.RGBA {
	var dst *image.RGBA
	switch src := from.(type) {
	case *image.RGBA:
		return src
	case *image.NRGBA:
		dst = &image.RGBA{Pix: src.Pix, Stride: src.Stride, Rect: src.Rect}
	default:
		dst = image.NewRGBA(from.Bounds())
	}
	draw.Draw(dst, dst.Rect, from, from.Bounds().Min, draw.Src)
	return dst
}

// shrunk is a picture, and copies of it that are each half as big as the last.
func shrunk(img *image.RGBA) []*image.RGBA {
	sizes := []*image.RGBA{img}
	for range levels(img.Rect.Dx(), img.Rect.Dy()) - 1 {
		img = halved(img)
		sizes = append(sizes, img)
	}
	return sizes
}

// halved makes one dot from every four.
func halved(img *image.RGBA) *image.RGBA {
	half := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx()/2, img.Rect.Dy()/2))
	// Walk adjacent pixel pairs in each row. Width and height round
	// down, so neither an odd edge nor row padding enters the average.
	for y := range half.Rect.Dy() {
		top := img.Pix[2*y*img.Stride:]
		bottom := top[img.Stride:]
		row := half.Pix[y*half.Stride:]
		for x := range half.Rect.Dx() {
			a, b := top[x*8:][:8], bottom[x*8:][:8]
			for i := range 4 {
				sum := int(a[i]) + int(a[i+4]) + int(b[i]) + int(b[i+4])
				row[x*4+i] = uint8((sum + 2) / 4)
			}
		}
	}
	return half
}

// Large halls use the renderer's own filtering. Storing a full second
// pyramid for them would take more memory than the visible scene.
func levels(w, h int) int {
	n := 1
	if w < Background {
		for n < 4 && min(w, h) >= 16 {
			w, h = w/2, h/2
			n++
		}
	}
	return n
}

// The format revision is independent of simulation and save versions.
const format = 1

// Pack writes tightly packed RGBA levels. PNG decoding, alpha conversion
// and downsampling happen once on the build machine.
func Pack(dst io.Writer, files fs.FS, path string) error {
	sizes, err := source(files, path)
	if err != nil {
		return err
	}
	w := zlib.NewWriter(dst)
	size := sizes[0].Rect.Size()
	header := [3]uint32{format, uint32(size.X), uint32(size.Y)}
	if err := binary.Write(w, binary.LittleEndian, header); err != nil {
		return err
	}
	for _, img := range sizes {
		if _, err := w.Write(img.Pix); err != nil {
			return err
		}
	}
	return w.Close()
}

// Validate dimensions before allocating. Consume through EOF so damaged
// downloads fail their checksum instead of producing visual corruption.
func unpack(src io.Reader) ([]*image.RGBA, error) {
	r, err := zlib.NewReader(src)
	if err != nil {
		return nil, err
	}
	sizes, err := readLevels(r)
	return sizes, errors.Join(err, r.Close())
}

func readLevels(r io.Reader) ([]*image.RGBA, error) {
	var header [3]uint32
	if err := binary.Read(r, binary.LittleEndian, &header); err != nil {
		return nil, err
	}
	if err := validate(header); err != nil {
		return nil, err
	}
	w, h := int(header[1]), int(header[2])
	sizes := make([]*image.RGBA, levels(w, h))
	for i := range sizes {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if _, err := io.ReadFull(r, img.Pix); err != nil {
			return nil, err
		}
		sizes[i] = img
		w, h = w/2, h/2
	}
	if _, err := io.ReadFull(r, make([]byte, 1)); err != io.EOF {
		return nil, errors.New("invalid end of prepared picture")
	}
	return sizes, nil
}

func validate(header [3]uint32) error {
	w, h := header[1], header[2]
	if header[0] != format || w == 0 || h == 0 || uint64(w)*uint64(h) > 32<<20 {
		return errors.New("invalid prepared picture header")
	}
	return nil
}
