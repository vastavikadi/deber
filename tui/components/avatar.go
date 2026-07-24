package components

import (
	"bufio"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vastavikadi/deber/tui/styles"
)

var DefaultAvatar = []string{
	"  ╭───────╮  ",
	"  │ ◠   ◠ │  ",
	"  │   ▽   │  ",
	"  │  ╰─╯  │  ",
	"  ╰───────╯  ",
	"   ╱│   │╲   ",
	"  ╱ │   │ ╲  ",
}

// RenderAvatar renders the user's avatar. If an image path is provided,
// it converts the image to a Unicode block art representation.
// Otherwise, it renders the default ASCII avatar.
func RenderAvatar(imagePath string, width, height int) string {
	if imagePath != "" {
		art, err := imageToBlockArt(imagePath, width, height)
		if err == nil {
			return art
		}
	}

	return renderDefaultAvatar()
}

// renderDefaultAvatar renders the built-in ASCII avatar with styling.
func renderDefaultAvatar() string {
	var sb strings.Builder
	for i, line := range DefaultAvatar {
		if i > 0 {
			sb.WriteRune('\n')
		}
		styled := lipgloss.NewStyle().
			Foreground(styles.AccentGlow).
			Render(line)
		sb.WriteString(styled)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.AccentPrimary).
		Padding(0, 1).
		Render(sb.String())
}

// AvatarFrame wraps an avatar string in a circular-ish frame with accent border.
func AvatarFrame(avatar string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.AccentPrimary).
		Padding(0, 1).
		Render(avatar)
}

// imageToBlockArt converts an image file to Unicode half-block art.
func imageToBlockArt(path string, targetWidth, targetHeight int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open image: %w", err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return "", fmt.Errorf("decode image: %w", err)
	}

	bounds := img.Bounds()
	srcW := bounds.Max.X - bounds.Min.X
	srcH := bounds.Max.Y - bounds.Min.Y

	if targetWidth <= 0 {
		targetWidth = 16
	}
	if targetHeight <= 0 {
		targetHeight = 8
	}

	pixelRows := targetHeight * 2

	var sb strings.Builder
	for row := 0; row < pixelRows; row += 2 {
		if row > 0 {
			sb.WriteRune('\n')
		}
		for col := 0; col < targetWidth; col++ {
			// Map terminal coordinates to image coordinates
			srcX := bounds.Min.X + (col*srcW)/targetWidth
			srcY1 := bounds.Min.Y + (row*srcH)/pixelRows
			srcY2 := bounds.Min.Y + ((row+1)*srcH)/pixelRows

			// Get colors for top and bottom pixel
			r1, g1, b1, _ := img.At(srcX, srcY1).RGBA()
			r2, g2, b2, _ := img.At(srcX, srcY2).RGBA()

			// Convert from 16-bit to 8-bit color
			fg := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r1>>8, g1>>8, b1>>8))
			bg := lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r2>>8, g2>>8, b2>>8))

			char := lipgloss.NewStyle().
				Foreground(fg).
				Background(bg).
				Render("▀")
			sb.WriteString(char)
		}
	}

	return sb.String(), nil
}

func LoadAvatarFromFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}
