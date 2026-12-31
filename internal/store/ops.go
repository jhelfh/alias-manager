package store

import "fmt"

func find(list []Alias, name string) int {
	for i, a := range list {
		if a.Name == name {
			return i
		}
	}
	return -1
}

func (s *Store) Add(a Alias) error {
	if err := a.Validate(); err != nil {
		return err
	}
	return s.Update(func(list []Alias) ([]Alias, error) {
		if find(list, a.Name) >= 0 {
			return nil, fmt.Errorf("%w: %q", ErrExists, a.Name)
		}
		return append(list, a), nil
	})
}

func (s *Store) Edit(name, command string) error {
	if err := ValidateCommand(command); err != nil {
		return err
	}
	return s.Update(func(list []Alias) ([]Alias, error) {
		i := find(list, name)
		if i < 0 {
			return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		list[i].Command = command
		return list, nil
	})
}

func (s *Store) Rename(oldName, newName string) error {
	if err := ValidateName(newName); err != nil {
		return err
	}
	return s.Update(func(list []Alias) ([]Alias, error) {
		i := find(list, oldName)
		if i < 0 {
			return nil, fmt.Errorf("%w: %q", ErrNotFound, oldName)
		}
		if oldName != newName && find(list, newName) >= 0 {
			return nil, fmt.Errorf("%w: %q", ErrExists, newName)
		}
		list[i].Name = newName
		return list, nil
	})
}

func (s *Store) Delete(name string) error {
	return s.Update(func(list []Alias) ([]Alias, error) {
		i := find(list, name)
		if i < 0 {
			return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		return append(list[:i], list[i+1:]...), nil
	})
}
