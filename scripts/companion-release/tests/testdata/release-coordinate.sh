# shellcheck shell=bash
# The release coordinate the release shell tests and their mocks exercise.
# advance-release-coordinate shifts this file on every move, so the tests stop
# restating the coordinate line by line. A test reads its expected value here,
# never from the script it checks, so a script the move missed still fails.
# The values are exported because the test git hook reads them, and the gh
# mocks take the tag as MOCK_RELEASE_PREP_TAG and MOCK_TAP_RELEASE_TAG.
export coord_phase='A66' coord_tag='v0.60.6' coord_version='0.60.6'
export coord_prior_phase='A65' coord_prior_tag='v0.60.5' coord_prior_version='0.60.5'
export MOCK_RELEASE_PREP_TAG="$coord_tag" MOCK_TAP_RELEASE_TAG="$coord_tag"
