package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

type Cover struct {
	header string
	lines  map[string]struct{}
}

func NewCover() *Cover {
	return &Cover{
		lines: make(map[string]struct{}),
	}
}

func (c *Cover) Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	ok := s.Scan()
	if !ok {
		return fmt.Errorf("empty file")
	}

	c.header = s.Text()

	for s.Scan() {
		line := s.Text()
		_, ok := c.lines[line]
		if ok {
			continue
		}

		c.lines[line] = struct{}{}
	}

	return s.Err()
}

func (c *Cover) Save(path string) error {
	lines := make([]string, 0, len(c.lines))
	for l := range c.lines {
		lines = append(lines, l)
	}

	slices.Sort(lines)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(c.header + "\n")
	if err != nil {
		return err
	}

	for _, line := range lines {
		_, err = f.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
