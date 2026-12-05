package core

type videoInfoSetter struct {
	codec      bool
	resolution bool
	bitrate    bool
}

type audioInfoSetter struct {
	codec      bool
	sampleRate bool
	bitrate    bool
}

type ffprobeStream struct {
	CodecType string `json:"codec_type"`
	CodecName string `json:"codec_name"`

	Width  int `json:"width"`
	Height int `json:"height"`

	SampleRate string `json:"sample_rate"`
	BitRate    string `json:"bit_rate"`

	Duration string `json:"duration"`

	Disposition  ffprobeStreamDisposition    `json:"disposition"`
	SideDataList []ffprobeStreamSideDataList `json:"side_data_list"`
}

type ffprobeStreamDisposition struct {
	AttachedPic     int `json:"attached_pic"`
	TimedThumbnails int `json:"timed_thumbnails"`
	StillImage      int `json:"still_image"`
}

type ffprobeStreamSideDataList struct {
	SideDataType string `json:"side_data_type"`
	Rotation     *int   `json:"rotation"`
}
