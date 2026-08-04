package guides

import "autogo/internal/resources/model"

var versionContent = `{{AUTOGO_VERSION}}
`

var version = model.Asset{
	ID:      "VERSION",
	Path:    "VERSION",
	Content: model.DecodeRawContent(versionContent),
	Mode:    model.ModeFile,
}
