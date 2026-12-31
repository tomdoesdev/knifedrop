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

// Image keeps the original pixels first. An opaque backdrop lets a panel
// skip the scene behind it without scanning a full texture at load time.
type Image struct {
	Sizes    []*image.RGBA
	Backdrop bool
}

// Read accepts both development PNGs and packaged textures. Development
// projects never need to rebuild a cache before trying a new drawing.
func Read(files fs.FS, name string) (Image, error) {
	file, err := files.Open(name + ".rgba")
	if errors.Is(err, fs.ErrNotExist) {
		return source(files, name+".png")
	}
	if err != nil {
		return Image{}, err
	}
	img, err := unpack(file)
	return img, errors.Join(err, file.Close())
}

// Find reports a missing picture without decoding it. Like Read, it takes
// a name without an extension, so a check can't pass in only one format.
func Find(files fs.FS, name string) error {
	_, err := fs.Stat(files, name+".rgba")
	if errors.Is(err, fs.ErrNotExist) {
		_, err = fs.Stat(files, name+".png")
	}
	return err
}

func source(files fs.FS, name string) (Image, error) {
	file, err := files.Open(name)
	if err != nil {
		return Image{}, err
	}
	from, err := png.Decode(file)
	if err = errors.Join(err, file.Close()); err != nil {
		return Image{}, err
	}
	img := premultiply(from)
	return Image{shrunk(img), img.Rect.Dx() >= Background && img.Opaque()}, nil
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
const format = 2

type header struct {
	Version, Width, Height uint32
	Backdrop               bool
}

// Pack writes tightly packed RGBA levels. PNG decoding, alpha conversion
// and downsampling happen once on the build machine.
func Pack(dst io.Writer, files fs.FS, path string) error {
	img, err := source(files, path)
	if err != nil {
		return err
	}
	w := zlib.NewWriter(dst)
	size := img.Sizes[0].Rect.Size()
	meta := header{format, uint32(size.X), uint32(size.Y), img.Backdrop}
	if err := binary.Write(w, binary.LittleEndian, meta); err != nil {
		return err
	}
	for _, level := range img.Sizes {
		if _, err := w.Write(level.Pix); err != nil {
			return err
		}
	}
	return w.Close()
}

// Validate dimensions before allocating. Consume through EOF so damaged
// downloads fail their checksum instead of producing visual corruption.
func unpack(src io.Reader) (Image, error) {
	r, err := zlib.NewReader(src)
	if err != nil {
		return Image{}, err
	}
	img, err := readLevels(r)
	return img, errors.Join(err, r.Close())
}

func readLevels(r io.Reader) (Image, error) {
	var meta header
	if err := binary.Read(r, binary.LittleEndian, &meta); err != nil {
		return Image{}, err
	}
	if err := meta.validate(); err != nil {
		return Image{}, err
	}
	w, h := int(meta.Width), int(meta.Height)
	sizes := make([]*image.RGBA, levels(w, h))
	for i := range sizes {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if _, err := io.ReadFull(r, img.Pix); err != nil {
			return Image{}, err
		}
		sizes[i] = img
		w, h = w/2, h/2
	}
	if _, err := io.ReadFull(r, make([]byte, 1)); err != io.EOF {
		return Image{}, errors.New("invalid end of prepared picture")
	}
	return Image{sizes, meta.Backdrop}, nil
}

func (meta header) validate() error {
	w, h := meta.Width, meta.Height
	if meta.Version != format || w == 0 || h == 0 || uint64(w)*uint64(h) > 32<<20 {
		return errors.New("invalid prepared picture header")
	}
	return nil
}
