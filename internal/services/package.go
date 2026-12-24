package services

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PackageService handles package operations
type PackageService struct {
	basePath string
	pkgDir   string
}

// NewPackageService creates a new package service
func NewPackageService(basePath string) *PackageService {
	pkgDir := filepath.Join(basePath, "packages")
	os.MkdirAll(pkgDir, 0755)
	return &PackageService{
		basePath: basePath,
		pkgDir:   pkgDir,
	}
}

// Package represents a software package
type Package struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Size        int64                  `json:"size"`
	MD5         string                 `json:"md5"`
	Description string                 `json:"description"`
	UploadTime  string                 `json:"upload_time"`
	Path        string                 `json:"path"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// GetPackages returns list of available packages
func (s *PackageService) GetPackages() ([]Package, error) {
	var packages []Package

	entries, err := os.ReadDir(s.pkgDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".tar.gz") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		filePath := filepath.Join(s.pkgDir, entry.Name())
		md5sum, _ := calculateMD5(filePath)

		pkg := Package{
			ID:         generatePackageID(entry.Name()),
			Name:       strings.TrimSuffix(entry.Name(), ".tar.gz"),
			Size:       info.Size(),
			MD5:        md5sum,
			UploadTime: info.ModTime().Format(time.RFC3339),
			Path:       filePath,
			Metadata: map[string]interface{}{
				"files": 0,
			},
		}

		packages = append(packages, pkg)
	}

	return packages, nil
}

// UploadPackage handles file upload
func (s *PackageService) UploadPackage(filename string, fileData io.Reader) (*Package, error) {
	// Validate filename
	if !strings.HasSuffix(filename, ".tar.gz") {
		return nil, fmt.Errorf("不支持的文件格式，仅支持 .tar.gz")
	}

	// Create file
	filePath := filepath.Join(s.pkgDir, filename)
	file, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Write file
	if _, err := io.Copy(file, fileData); err != nil {
		os.Remove(filePath)
		return nil, err
	}

	// Calculate MD5
	md5sum, err := calculateMD5(filePath)
	if err != nil {
		return nil, err
	}

	// Get file info
	info, _ := os.Stat(filePath)

	pkg := &Package{
		ID:         generatePackageID(filename),
		Name:       strings.TrimSuffix(filename, ".tar.gz"),
		Size:       info.Size(),
		MD5:        md5sum,
		UploadTime: time.Now().Format(time.RFC3339),
		Path:       filePath,
	}

	return pkg, nil
}

// GetPackageDetail returns detailed package information
func (s *PackageService) GetPackageDetail(packageID string) (*Package, error) {
	packages, err := s.GetPackages()
	if err != nil {
		return nil, err
	}

	for _, pkg := range packages {
		if pkg.ID == packageID {
			return &pkg, nil
		}
	}

	return nil, fmt.Errorf("包不存在")
}

// DeletePackage removes a package
func (s *PackageService) DeletePackage(packageID string) error {
	packages, err := s.GetPackages()
	if err != nil {
		return err
	}

	for _, pkg := range packages {
		if pkg.ID == packageID {
			return os.Remove(pkg.Path)
		}
	}

	return fmt.Errorf("包不存在")
}

// calculateMD5 calculates MD5 hash of a file
func calculateMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// generatePackageID generates a unique package ID
func generatePackageID(filename string) string {
	return strings.TrimSuffix(filename, ".tar.gz")
}