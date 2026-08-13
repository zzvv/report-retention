package report

import (
	"bufio"
	"errors"
	"strings"
)

type Service struct {
	store  *Store
	reader FileReader
}

func NewService(store *Store, reader FileReader) *Service {
	return &Service{store: store, reader: reader}
}

func (s *Service) Archive(id, path string) (Archive, error) {
	if id == "" || path == "" {
		return Archive{}, errors.New("archive id and path are required")
	}
	file, err := s.reader.Open(path)
	if err != nil {
		return Archive{}, err
	}
	// BUG: the archive reader is not closed after the summary is extracted.
	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return Archive{}, err
		}
		return Archive{}, errors.New("report is empty")
	}
	archive := Archive{ID: id, Path: path, Summary: strings.TrimSpace(scanner.Text())}
	s.store.Save(archive)
	return archive, nil
}
