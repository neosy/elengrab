package dtypes

type MediaStorageOptions struct {
	IncludeTitleInFilename bool
	FilenameMode           FilenameConversionMode
}

type MediaExportOptions struct {
	FilenameMode FilenameConversionMode
}
