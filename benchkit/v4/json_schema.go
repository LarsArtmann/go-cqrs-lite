package benchkit

import "sort"

// ExpectedJSONFields returns the canonical set of top-level JSON field names
// in a Result. This is used by schema-stability tests to verify that the
// JSON shape hasn't changed across versions.
func ExpectedJSONFields() []string {
	return []string{
		"backend",
		"profile",
		"timestamp",
		"duration",
		"schemaVersion",
		"environment",
		"workers",
		"streams",
		"eventsPerStream",
		"totalEvents",
		"payloadBytesPerEvent",
		"rawSinkLatency",
		"writeLatency",
		"writeThroughput",
		"loadLatency",
		"coldReadLatency",
		"readAllTime",
		"readFromTime",
		"readModelGet",
		"readModelSet",
		"projectionLag",
		"projectionEvents",
		"journeyLatency",
		"journeyProjectionLatency",
		"journeyQueryLatency",
		"queryHitLatency",
		"queryMissLatency",
		"queryPaginatedLatency",
		"snapshotColdLatency",
		"snapshotLoadLatency",
		"cacheMissLatency",
		"cacheHitLatency",
		"gcCount",
		"gcTotalPause",
		"gcMaxPause",
		"gcMeanPause",
		"allocCount",
		"allocBytes",
		"allocsPerOp",
		"bytesPerOp",
		"gcPercent",
		"tailRatio",
		"metaEngineScanLatency",
		"metaEnginePointReadLatency",
		"metaEngineApplyConcurrent",
		"metaEngineScanResults",
		"metaEngineSQLiteApplyThroughput",
		"metaEngineSQLiteScanLatency",
		"metaEngineSQLitePointReadLatency",
		"writeTailRatio",
		"memory",
		"cpu",
		"cpuShare",
		"sysShare",
		"peakRssBytes",
		"majorFaults",
		"voluntarySwitches",
		"involuntarySwitches",
		"bound",
		"writeSyscalls",
		"writeBytes",
		"gcCpuShare",
		"disk",
		"codec",
	}
}

// VerifyJSONFields checks that the marshaled JSON contains all expected
// top-level field names. Returns the list of missing fields (empty if all
// present). This is the programmatic equivalent of a golden-file test:
// if the Result struct changes shape, this will catch it.
func VerifyJSONFields(jsonKeys []string) []string {
	expected := ExpectedJSONFields()

	lookup := make(map[string]bool, len(jsonKeys))
	for _, k := range jsonKeys {
		lookup[k] = true
	}

	var missing []string

	for _, e := range expected {
		if !lookup[e] {
			missing = append(missing, e)
		}
	}

	sort.Strings(missing)

	return missing
}
