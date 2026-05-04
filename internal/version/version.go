// Copyright 2024 The go-crazy-tools Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package version provides compile-time version constants for go-crazy-tools.
// These constants are used by all public packages to expose consistent version
// information without requiring reflection or runtime parsing.
package version

// Current is the current semantic version of the go-crazy-tools module.
// It follows the format "vMAJOR.MINOR.PATCH[-pre]".
const Current = "v0.1.0"

// Major is the major version component.
const Major = 0

// Minor is the minor version component.
const Minor = 1

// Patch is the patch version component.
const Patch = 0
