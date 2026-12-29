// Copyright 2025 Colton Loftus
// SPDX-License-Identifier: AGPL-3.0-only

package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/C-Loftus/QuickPiperAudiobook/internal/binarymanagers"
	"github.com/C-Loftus/QuickPiperAudiobook/internal/binarymanagers/ffmpeg"
	"github.com/C-Loftus/QuickPiperAudiobook/internal/binarymanagers/piper"

	"github.com/stretchr/testify/require"
)

func TestQuickPiperAudiobookWithWav(t *testing.T) {

	t.Run("end to end with wav and plaintext", func(t *testing.T) {

		file, err := os.CreateTemp("", "*-test.txt")
		require.NoError(t, err)
		defer func() { _ = file.Close() }()
		defer func() { _ = os.Remove(file.Name()) }()
		_, err = file.WriteString("This is some test data that will be converted to speech.")
		require.NoError(t, err)

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     false,
			Chapters:        false,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		err = os.Remove(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".wav"))
	})

	t.Run("end to end with epub and wav", func(t *testing.T) {

		conf := AudiobookArgs{
			FileName:        filepath.Join("testdata", "titlepage_and_2_chapters.epub"),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     false,
			Chapters:        false,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		err = os.Remove(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".wav"))
	})

	t.Run("failure when output dir is non existent", func(t *testing.T) {

		file, err := os.CreateTemp("", "*-test.txt")
		require.NoError(t, err)
		defer func() { _ = file.Close() }()
		defer func() { _ = os.Remove(file.Name()) }()

		const nonexistentDir = "nonexistentDir/foo/bar"
		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: nonexistentDir,
			SpeakUTF8:       false,
			OutputAsMp3:     false,
			Chapters:        false,
		}

		_, err = QuickPiperAudiobook(conf)
		require.Error(t, err)
		require.Contains(t, err.Error(), nonexistentDir)
	})

	t.Run("failure when epub is invalid", func(t *testing.T) {

		const badFile = "testdata/invalid_epub.epub"
		conf := AudiobookArgs{
			FileName:        badFile,
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     false,
			Chapters:        false,
		}

		_, err := QuickPiperAudiobook(conf)
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid ZIP file")
	})
}

func TestQuickPiperAudiobookWithMp3(t *testing.T) {

	t.Run("end to end with mp3", func(t *testing.T) {

		file, err := os.CreateTemp("", "*-test.txt")
		require.NoError(t, err)
		defer func() { _ = file.Close() }()
		_, err = file.WriteString("This is some test data that will be converted to speech.")
		require.NoError(t, err)

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     true,
			Chapters:        false,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".mp3"))
	})

	t.Run("end to end; epub has one chapter and title page that is skipped", func(t *testing.T) {

		file, err := os.Open(filepath.Join("testdata", "titlepage_and_1_chapter.epub"))
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     true,
			Chapters:        true,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".mp3"))
	})

	t.Run("end to end; epub has 2 chapters and a title page that is skipped", func(t *testing.T) {

		file, err := os.Open(filepath.Join("testdata", "titlepage_and_2_chapters.epub"))
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     true,
			Chapters:        true,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".mp3"))
	})

	t.Run("end to end with no concurrency; epub has 2 chapters and a title page that is skipped", func(t *testing.T) {

		file, err := os.Open(filepath.Join("testdata", "titlepage_and_2_chapters.epub"))
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "en_US-lessac-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       false,
			OutputAsMp3:     true,
			Chapters:        true,
			Threads:         1,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".mp3"))
	})

}

func TestQuickPiperAudiobookWithUTF8(t *testing.T) {

	t.Run("end to end with Chinese", func(t *testing.T) {

		file, err := os.Open(filepath.Join("testdata", "chinese.epub"))
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "zh_CN-huayan-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       true,
			OutputAsMp3:     true,
			Chapters:        true,
			Threads:         3,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".mp3"))

		showChapterCmd := []string{"ffprobe", "-i", outputFilename, "-show_chapters"}
		output, err := binarymanagers.Run(showChapterCmd)
		require.NoError(t, err)
		const heading1InChinese = "标题 1"
		require.Contains(t, output, heading1InChinese)
		const heading2InChinese = "标题 2"
		require.Contains(t, output, heading2InChinese)
	})

	t.Run("end to end with Chinese Markdown", func(t *testing.T) {

		file, err := os.Open(filepath.Join("testdata", "chinese.md"))
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		conf := AudiobookArgs{
			FileName:        file.Name(),
			Model:           "zh_CN-huayan-medium.onnx",
			OutputDirectory: ".",
			SpeakUTF8:       true,
			OutputAsMp3:     false,
			Chapters:        true,
			Threads:         4,
		}

		outputFilename, err := QuickPiperAudiobook(conf)
		defer func() { _ = os.Remove(outputFilename) }()
		require.NoError(t, err)
		_, err = os.Stat(outputFilename)
		require.NoError(t, err)
		require.True(t, strings.HasSuffix(outputFilename, ".wav"))

	})
}

func TestSplitChaptersConfig(t *testing.T) {
	config := AudiobookArgs{
		FileName: "my book.epub", Model: "voice", OutputDirectory: t.TempDir(),
		SplitChapters: true,
	}
	require.NoError(t, sanityCheckConfig(&config))
	require.True(t, config.Chapters)
	require.True(t, config.SplitChapters)

	// A config file can enable chapter output for a mix of input formats.
	config.FileName = "notes.txt"
	require.NoError(t, sanityCheckConfig(&config))
	require.False(t, config.Chapters)
	require.False(t, config.SplitChapters)
}

func TestSplitChaptersExistingDestination(t *testing.T) {
	output := t.TempDir()
	dest := filepath.Join(output, "titlepage_and_2_chapters.chapters")
	require.NoError(t, os.Mkdir(dest, 0700))
	// The collision should be reported before invoking ebook-convert or Piper.
	_, err := processChapters(piper.PiperClient{}, AudiobookArgs{
		FileName:        filepath.Join("testdata", "titlepage_and_2_chapters.epub"),
		OutputDirectory: output,
		SplitChapters:   true,
	})
	require.ErrorContains(t, err, "chapter output already exists")
	require.DirExists(t, dest)
}

func TestPublishChapterFiles(t *testing.T) {
	dir := t.TempDir()
	staging := filepath.Join(dir, "staging")
	require.NoError(t, os.Mkdir(staging, 0700))
	destination := filepath.Join(dir, "my book.chapters")
	// Sections finish out of order. The title page and an image-only page were skipped.
	first := filepath.Join(staging, "z.mp3")
	second := filepath.Join(staging, "a.mp3")
	require.NoError(t, os.WriteFile(second, []byte("second"), 0600))
	require.NoError(t, os.WriteFile(first, []byte("first"), 0600))
	sections := []ffmpeg.Mp3Section{
		{}, {Mp3File: first, Title: "../bad/path"}, {}, {Mp3File: second},
	}

	require.NoError(t, publishChapterFiles(staging, destination, sections))
	files, err := os.ReadDir(destination)
	require.NoError(t, err)
	require.Len(t, files, 2)
	for i, name := range []string{"0001.mp3", "0002.mp3"} {
		require.Equal(t, name, files[i].Name())
		data, err := os.ReadFile(filepath.Join(destination, name))
		require.NoError(t, err)
		require.Equal(t, []string{"first", "second"}[i], string(data))
	}
}

func TestPublishChapterFilesFailure(t *testing.T) {
	dir := t.TempDir()
	destination := filepath.Join(dir, "book.chapters")
	t.Run("no audio", func(t *testing.T) {
		err := publishChapterFiles(t.TempDir(), destination, []ffmpeg.Mp3Section{{}})
		require.Error(t, err)
		require.NoDirExists(t, destination)
	})
	t.Run("failed move leaves no partial book", func(t *testing.T) {
		staging := t.TempDir()
		source := filepath.Join(staging, "source.mp3")
		require.NoError(t, os.WriteFile(source, []byte("first"), 0600))
		err := publishChapterFiles(staging, destination, []ffmpeg.Mp3Section{
			{Mp3File: source}, {Mp3File: filepath.Join(staging, "missing.mp3")},
		})
		require.Error(t, err)
		require.NoDirExists(t, destination)
	})
	t.Run("never overwrites existing tracks", func(t *testing.T) {
		require.NoError(t, os.Mkdir(destination, 0700))
		track := filepath.Join(destination, "0001.mp3")
		require.NoError(t, os.WriteFile(track, []byte("previous"), 0600))
		staging := t.TempDir()
		source := filepath.Join(staging, "source.mp3")
		require.NoError(t, os.WriteFile(source, []byte("new"), 0600))
		err := publishChapterFiles(staging, destination, []ffmpeg.Mp3Section{{Mp3File: source}})
		require.Error(t, err)
		data, err := os.ReadFile(track)
		require.NoError(t, err)
		require.Equal(t, "previous", string(data))
	})
}
