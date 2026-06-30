package invisible

import "archive/zip"

type zipReadCloser = zip.ReadCloser
type zipFile = zip.File

// ZipOpen 打开 zip 文件的包装函数(供 pptx/xlsx/docx 复用)
func ZipOpen(path string) (*zip.ReadCloser, error) {
	return zip.OpenReader(path)
}
