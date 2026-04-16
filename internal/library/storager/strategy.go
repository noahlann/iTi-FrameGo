package storager

import (
	"strings"

	"iTi-FrameGo/internal/model"
)

const (
	MiB = 1024 * 1024

	UploadModeSinglePut = "single_put"
	UploadModeMultipart = "multipart"
	UploadModeInstant   = "instant"
	UploadModeRelaySingle = "relay_single"
	UploadModeRelayChunked = "relay_chunked"
	UploadModeDirectMultipart = "direct_multipart"

	UploadTransportAuto         = "auto"
	UploadTransportRelayForm    = "relay-form-data"
	UploadTransportRelayStream  = "relay-stream"
	UploadTransportDirect       = "direct"

	RelayTransportFormData = "form-data"
	RelayTransportStream   = "stream"

	DriverUploadModeRelay  = "relay"
	DriverUploadModeDirect = "direct"

	HashModeBalanced = "balanced"

	NativePartModeStream       = "stream"
	NativePartModeSeekOrReader = "seek_or_readerat"
	NativePartModeMemoryBuffer = "memory_buffer"

	ProviderChecksumNone   = "none"
	ProviderChecksumETag   = "etag"
	ProviderChecksumCRC64  = "crc64"
	ProviderChecksumQiniu  = "qiniu_hash"
	ProviderChecksumS3Like = "s3_checksum"
)

type DriverCapabilityProfile struct {
	SupportsSinglePutStream bool
	SupportsNativeMultipart bool
	NativePartMode          string
	RecommendedThreshold    int64
	DefaultPartSize         int64
	MaxPartCount            int
	ProviderChecksumKind    string
	AutoStrategyDefault     string
}

type UploadExecutionPlan struct {
	UploadMode           string `json:"uploadMode"`
	MultipartStrategy    string `json:"multipartStrategy"`
	PartSize             int64  `json:"partSize"`
	HashMode             string `json:"hashMode"`
	NeedClientSha256     bool   `json:"needClientSha256"`
	VerifyPartSha256     bool   `json:"verifyPartSha256"`
	VerifyFullSha256Sync bool   `json:"verifyFullSha256Sync"`
	EnqueueAsyncVerify   bool   `json:"enqueueAsyncVerify"`
}

type UploadSessionDecision struct {
	Mode           string `json:"mode"`
	RelayTransport string `json:"relayTransport"`
	Driver         string `json:"driver"`
	Provider       string `json:"provider"`
	ChunkSize      int64  `json:"chunkSize"`
	TotalParts     int    `json:"totalParts"`
	HashRequired   bool   `json:"hashRequired"`
}

func builtinCapabilityProfiles() map[string]DriverCapabilityProfile {
	return map[string]DriverCapabilityProfile{
		DriverLocal: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeStream,
			RecommendedThreshold:    100 * MiB,
			DefaultPartSize:         8 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumNone,
			AutoStrategyDefault:     MultipartStrategyNative,
		},
		DriverOss: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeStream,
			RecommendedThreshold:    100 * MiB,
			DefaultPartSize:         8 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumCRC64,
			AutoStrategyDefault:     MultipartStrategyNative,
		},
		DriverCos: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeStream,
			RecommendedThreshold:    100 * MiB,
			DefaultPartSize:         8 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumCRC64,
			AutoStrategyDefault:     MultipartStrategyNative,
		},
		DriverMinio: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeStream,
			RecommendedThreshold:    128 * MiB,
			DefaultPartSize:         16 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumS3Like,
			AutoStrategyDefault:     MultipartStrategyNative,
		},
		DriverQiNiu: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeStream,
			RecommendedThreshold:    100 * MiB,
			DefaultPartSize:         8 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumQiniu,
			AutoStrategyDefault:     MultipartStrategyNative,
		},
		DriverUCloud: {
			SupportsSinglePutStream: true,
			SupportsNativeMultipart: true,
			NativePartMode:          NativePartModeMemoryBuffer,
			RecommendedThreshold:    100 * MiB,
			DefaultPartSize:         8 * MiB,
			MaxPartCount:            10000,
			ProviderChecksumKind:    ProviderChecksumETag,
			AutoStrategyDefault:     MultipartStrategyLocalSpool,
		},
	}
}

func (m *Manager) resolveCapabilityProfile(driverName string) DriverCapabilityProfile {
	driverName = strings.ToLower(strings.TrimSpace(driverName))
	if driverName == "" && m != nil {
		driverName = m.defaultName
	}
	if profile, ok := m.capabilityProfiles[driverName]; ok {
		return profile
	}
	return DriverCapabilityProfile{
		SupportsSinglePutStream: true,
		RecommendedThreshold:    100 * MiB,
		DefaultPartSize:         8 * MiB,
		MaxPartCount:            10000,
		ProviderChecksumKind:    ProviderChecksumNone,
		AutoStrategyDefault:     MultipartStrategyLocalSpool,
	}
}

func (m *Manager) ResolveUploadExecutionPlan(driverName string, size int64, uploadMode string) (*UploadExecutionPlan, error) {
	if m == nil {
		return nil, ErrDriverInitFailed
	}
	if driverName == "" {
		driverName = m.defaultName
	}
	profile := m.resolveCapabilityProfile(driverName)

	switch uploadMode {
	case UploadModeSinglePut:
		return &UploadExecutionPlan{
			UploadMode:           UploadModeSinglePut,
			HashMode:             HashModeBalanced,
			NeedClientSha256:     false,
			VerifyPartSha256:     false,
			VerifyFullSha256Sync: true,
			EnqueueAsyncVerify:   false,
		}, nil

	case UploadModeMultipart:
		strategy := m.resolveMultipartStrategy(driverName)
		if strategy == MultipartStrategyAuto {
			strategy = profile.AutoStrategyDefault
			if strategy == "" {
				if profile.SupportsNativeMultipart {
					strategy = MultipartStrategyNative
				} else {
					strategy = MultipartStrategyLocalSpool
				}
			}
		}
		if driverName == DriverLocal {
			strategy = MultipartStrategyNative
		}
		if strategy == MultipartStrategyNative && !profile.SupportsNativeMultipart {
			return nil, ErrInvalidConfig
		}
		partSize := m.effectiveMultipartPartSize(driverName, size, strategy, profile)
		verifyFullSync := strategy == MultipartStrategyLocalSpool || driverName == DriverLocal
		return &UploadExecutionPlan{
			UploadMode:           UploadModeMultipart,
			MultipartStrategy:    strategy,
			PartSize:             partSize,
			HashMode:             HashModeBalanced,
			NeedClientSha256:     strategy == MultipartStrategyNative && !verifyFullSync,
			VerifyPartSha256:     true,
			VerifyFullSha256Sync: verifyFullSync,
			EnqueueAsyncVerify:   strategy == MultipartStrategyNative && !verifyFullSync,
		}, nil
	}

	return nil, ErrInvalidConfig
}

func (m *Manager) EffectiveMultipartThreshold(driverName string) int64 {
	profile := m.resolveCapabilityProfile(driverName)
	return m.effectiveMultipartThreshold(driverName, profile)
}

func (m *Manager) EffectiveMultipartPartSize(driverName string, size int64, strategy string) int64 {
	profile := m.resolveCapabilityProfile(driverName)
	return m.effectiveMultipartPartSize(driverName, size, strategy, profile)
}

func (m *Manager) ShouldUseMultipart(driverName string, size int64) bool {
	if size <= 0 {
		return false
	}
	return size > m.EffectiveMultipartThreshold(driverName)
}

func (m *Manager) effectiveMultipartThreshold(driverName string, profile DriverCapabilityProfile) int64 {
	if m == nil || m.config == nil {
		return profile.RecommendedThreshold
	}
	if value := driverMultipartThreshold(m.config, driverName); value > 0 {
		return value
	}
	if m.config.MultipartThreshold > 0 {
		return m.config.MultipartThreshold
	}
	return profile.RecommendedThreshold
}

func (m *Manager) effectiveMultipartPartSize(driverName string, size int64, strategy string, profile DriverCapabilityProfile) int64 {
	partSize := driverMultipartPartSize(m.config, driverName)
	if partSize <= 0 && m != nil && m.config != nil {
		partSize = m.config.MultipartPartSize
	}
	if partSize <= 0 {
		partSize = profile.DefaultPartSize
	}
	if partSize <= 0 {
		partSize = 8 * MiB
	}
	if strategy == MultipartStrategyNative && profile.NativePartMode == NativePartModeMemoryBuffer && partSize > 8*MiB {
		partSize = 8 * MiB
	}
	if size > 0 {
		partSize = normalizePartSize(size, partSize, profile.MaxPartCount)
	}
	return partSize
}

func normalizePartSize(size, partSize int64, maxPartCount int) int64 {
	if partSize <= 0 {
		partSize = 8 * MiB
	}
	if size <= 0 || maxPartCount <= 0 {
		return partSize
	}
	required := ceilDivInt64(size, int64(maxPartCount))
	if required > partSize {
		partSize = required
	}
	return partSize
}

func ceilDivInt64(numerator, denominator int64) int64 {
	if numerator <= 0 || denominator <= 0 {
		return 0
	}
	return (numerator + denominator - 1) / denominator
}

func driverMultipartThreshold(cfg *model.StorageConfig, driverName string) int64 {
	if cfg == nil {
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(driverName)) {
	case DriverOss:
		return cfg.OssThreshold
	case DriverCos:
		return cfg.CosThreshold
	case DriverMinio:
		return cfg.MinioThreshold
	case DriverQiNiu:
		return cfg.QiNiuThreshold
	case DriverUCloud:
		return cfg.UCloudThreshold
	default:
		return 0
	}
}

func driverMultipartPartSize(cfg *model.StorageConfig, driverName string) int64 {
	if cfg == nil {
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(driverName)) {
	case DriverOss:
		return cfg.OssPartSize
	case DriverCos:
		return cfg.CosPartSize
	case DriverMinio:
		return cfg.MinioPartSize
	case DriverQiNiu:
		return cfg.QiNiuPartSize
	case DriverUCloud:
		return cfg.UCloudPartSize
	default:
		return 0
	}
}

func (m *Manager) ResolveUploadSessionDecision(driverName string, size int64, transportMode string) (*UploadSessionDecision, error) {
	if m == nil {
		return nil, ErrDriverInitFailed
	}
	driverName = strings.ToLower(strings.TrimSpace(driverName))
	if driverName == "" {
		driverName = m.defaultName
	}
	driver := m.Get(driverName)
	if driver == nil {
		return nil, ErrDriverNotFound
	}

	normalizedTransport := normalizeUploadTransportMode(transportMode)
	shouldMultipart := size > m.EffectiveMultipartThreshold(driverName)
	providerSupportsDirect := supportsDirectMultipart(driver)
	driverUploadMode := m.resolveDriverUploadMode(driverName)
	if normalizedTransport == UploadTransportDirect && !providerSupportsDirect {
		return nil, ErrInvalidConfig
	}

	switch normalizedTransport {
	case UploadTransportRelayForm:
		if shouldMultipart {
			return m.buildRelayChunkedDecision(driverName, RelayTransportFormData, size), nil
		}
		return &UploadSessionDecision{
			Mode:           UploadModeRelaySingle,
			RelayTransport: RelayTransportFormData,
			Driver:         driverName,
			Provider:       driverName,
		}, nil

	case UploadTransportRelayStream:
		if shouldMultipart {
			return m.buildRelayChunkedDecision(driverName, RelayTransportStream, size), nil
		}
		return &UploadSessionDecision{
			Mode:           UploadModeRelaySingle,
			RelayTransport: RelayTransportStream,
			Driver:         driverName,
			Provider:       driverName,
		}, nil

	case UploadTransportDirect:
		return m.buildDirectMultipartDecision(driverName, size), nil

	default:
		if shouldMultipart && providerSupportsDirect && driverUploadMode == DriverUploadModeDirect {
			return m.buildDirectMultipartDecision(driverName, size), nil
		}
		if shouldMultipart {
			return m.buildRelayChunkedDecision(driverName, RelayTransportStream, size), nil
		}
		return &UploadSessionDecision{
			Mode:           UploadModeRelaySingle,
			RelayTransport: RelayTransportStream,
			Driver:         driverName,
			Provider:       driverName,
		}, nil
	}
}

func (m *Manager) buildDirectMultipartDecision(driverName string, size int64) *UploadSessionDecision {
	chunkSize := m.effectiveDriverMultipartPartSize(driverName, size)
	totalParts := calculatePartCount(size, chunkSize)
	return &UploadSessionDecision{
		Mode:         UploadModeDirectMultipart,
		Driver:       driverName,
		Provider:     driverName,
		ChunkSize:    chunkSize,
		TotalParts:   totalParts,
		HashRequired: true,
	}
}

func (m *Manager) buildRelayChunkedDecision(driverName, relayTransport string, size int64) *UploadSessionDecision {
	chunkSize := m.effectiveIngressChunkSize(size)
	return &UploadSessionDecision{
		Mode:           UploadModeRelayChunked,
		RelayTransport: relayTransport,
		Driver:         driverName,
		Provider:       driverName,
		ChunkSize:      chunkSize,
		TotalParts:     calculatePartCount(size, chunkSize),
	}
}

func supportsDirectMultipart(driver StorageDriver) bool {
	_, ok := driver.(DirectMultipartDriver)
	return ok
}

func normalizeUploadTransportMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case UploadTransportRelayForm:
		return UploadTransportRelayForm
	case UploadTransportRelayStream:
		return UploadTransportRelayStream
	case UploadTransportDirect:
		return UploadTransportDirect
	default:
		return UploadTransportAuto
	}
}

func (m *Manager) resolveDriverUploadMode(driverName string) string {
	if m == nil || m.config == nil {
		if isDefaultDirectDriver(driverName) {
			return DriverUploadModeDirect
		}
		return DriverUploadModeRelay
	}

	var mode string
	switch strings.ToLower(strings.TrimSpace(driverName)) {
	case DriverOss:
		mode = m.config.OssUploadMode
	case DriverCos:
		mode = m.config.CosUploadMode
	case DriverMinio:
		mode = m.config.MinioUploadMode
	case DriverQiNiu:
		mode = m.config.QiNiuUploadMode
	case DriverUCloud:
		mode = m.config.UCloudUploadMode
	case DriverLocal:
		mode = DriverUploadModeRelay
	}

	switch strings.ToLower(strings.TrimSpace(mode)) {
	case DriverUploadModeDirect:
		return DriverUploadModeDirect
	case DriverUploadModeRelay:
		return DriverUploadModeRelay
	default:
		if isDefaultDirectDriver(driverName) {
			return DriverUploadModeDirect
		}
		return DriverUploadModeRelay
	}
}

func isDefaultDirectDriver(driverName string) bool {
	switch strings.ToLower(strings.TrimSpace(driverName)) {
	case DriverOss, DriverCos, DriverMinio, DriverQiNiu:
		return true
	default:
		return false
	}
}

func (m *Manager) effectiveIngressChunkSize(size int64) int64 {
	partSize := int64(8 * MiB)
	maxPartCount := 10000
	if m != nil && m.config != nil {
		if m.config.IngressChunkSize > 0 {
			partSize = m.config.IngressChunkSize
		} else if m.config.MultipartPartSize > 0 {
			partSize = m.config.MultipartPartSize
		}
		if m.config.IngressMaxPartCount > 0 {
			maxPartCount = m.config.IngressMaxPartCount
		}
	}
	if size > 0 {
		partSize = normalizePartSize(size, partSize, maxPartCount)
	}
	return partSize
}

func (m *Manager) effectiveDriverMultipartPartSize(driverName string, size int64) int64 {
	profile := m.resolveCapabilityProfile(driverName)
	partSize := driverMultipartPartSize(m.config, driverName)
	if partSize <= 0 && m != nil && m.config != nil && m.config.MultipartPartSize > 0 {
		partSize = m.config.MultipartPartSize
	}
	if partSize <= 0 {
		partSize = profile.DefaultPartSize
	}
	if partSize <= 0 {
		partSize = 8 * MiB
	}
	if size > 0 {
		partSize = normalizePartSize(size, partSize, profile.MaxPartCount)
	}
	return partSize
}

func calculatePartCount(size, partSize int64) int {
	if size <= 0 {
		return 1
	}
	if partSize <= 0 || partSize >= size {
		return 1
	}
	return int(ceilDivInt64(size, partSize))
}
