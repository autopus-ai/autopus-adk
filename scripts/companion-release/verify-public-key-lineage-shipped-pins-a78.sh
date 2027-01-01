#!/usr/bin/env bash
# Historical phase chain and immutable predecessor pins copied unchanged
# from the coordinates helper. Source after the A57 helper and before the
# active coordinates so earlier tags can still be verified.
readonly A61_REPOSITORY='autopus-ai/autopus-adk' A62_TAG='v0.60.2' A62_VERSION='0.60.2'
readonly A62_REPOSITORY='autopus-ai/autopus-adk' A63_TAG='v0.60.3' A63_VERSION='0.60.3'
readonly A63_REPOSITORY='autopus-ai/autopus-adk' A64_TAG='v0.60.4' A64_VERSION='0.60.4'
readonly A64_REPOSITORY='autopus-ai/autopus-adk' A65_TAG='v0.60.5' A65_VERSION='0.60.5'
readonly A65_REPOSITORY='autopus-ai/autopus-adk' A66_TAG='v0.60.6' A66_VERSION='0.60.6'
readonly A66_REPOSITORY='autopus-ai/autopus-adk' A67_TAG='v0.60.7' A67_VERSION='0.60.7'
readonly A67_REPOSITORY='autopus-ai/autopus-adk' A68_TAG='v0.60.8' A68_VERSION='0.60.8'
readonly A68_REPOSITORY='autopus-ai/autopus-adk' A69_TAG='v0.60.9' A69_VERSION='0.60.9'
readonly A69_REPOSITORY='autopus-ai/autopus-adk' A70_TAG='v0.61.0' A70_VERSION='0.61.0'
readonly A70_REPOSITORY='autopus-ai/autopus-adk' A71_TAG='v0.62.0' A71_VERSION='0.62.0'
readonly A71_REPOSITORY='autopus-ai/autopus-adk' A72_TAG='v0.63.0' A72_VERSION='0.63.0'
readonly A72_REPOSITORY='autopus-ai/autopus-adk' A73_TAG='v0.64.0' A73_VERSION='0.64.0'
readonly A73_REPOSITORY='autopus-ai/autopus-adk' A74_TAG='v0.65.0' A74_VERSION='0.65.0'
readonly A74_REPOSITORY='autopus-ai/autopus-adk' A75_TAG='v0.66.0' A75_VERSION='0.66.0'
readonly A75_REPOSITORY='autopus-ai/autopus-adk' A76_TAG='v0.67.0' A76_VERSION='0.67.0'
readonly A76_REPOSITORY='autopus-ai/autopus-adk' A77_TAG='v0.68.0' A77_VERSION='0.68.0'
readonly A78_REPOSITORY='autopus-ai/autopus-adk' A79_TAG='v0.68.2' A79_VERSION='0.68.2'
# A78 shipped the same fifteen-asset set as A77 under the same owner, all
# measured from the immutable release 500902446. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A78_RELEASE_ID='500902446'
readonly A78_COMMIT_SHA='baf8ce2b87b75a579b6a213ccba057eb733c9f0c'
readonly A78_TREE_SHA='3b5c6a5209c1df24a9d93046dec063c9f9e88d3c'
readonly A78_TAG_OBJECT_SHA='0f4f0716427cf913e6d966c0541ef00a703825aa'
readonly A78_CHECKSUMS_SHA256='75793df3f011cd1311801c0f5126710f78f388f2a5c278bdde0bd95d40ef8f25'
readonly A78_AMD64_ARCHIVE_SHA256='2e347c5ac53273ece23863d358384ce1ad1cd07bcc33b26eb725d4ad5361cb86'
readonly A78_ARM64_ARCHIVE_SHA256='821f29f5321e4c06e13e4acf4b347fc39b53904607b0340b78cbc4cb1ab7eb55'
readonly A78_LINUX_AMD64_ARCHIVE_SHA256='68baa87b6b275b703dd96a76b888b5bde4eadd8a9bd8052ca903608237437958'
readonly A78_LINUX_ARM64_ARCHIVE_SHA256='d9faa0bb92c9cb6086bf907783d0c6d47401b74e093df0e947a5164b0c9eb7c9'
readonly A78_AMD64_MANIFEST_SHA256='116a473b5721dcb445c59c0facd416ae842e1606b99885c4e84d83eb5e8daaef'
readonly A78_ARM64_MANIFEST_SHA256='c0bd0900492f3e561642a80da1497a7762d9605118638554e3f425180ae7c338'
readonly A79_REPOSITORY='autopus-ai/autopus-adk' A80_TAG='v0.69.0' A80_VERSION='0.69.0'
# A79 shipped the same fifteen-asset set as A78 under the same owner, all
# measured from the immutable release 502768429. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A79_RELEASE_ID='502768429'
readonly A79_COMMIT_SHA='7a43a6d6fdc147b2a1e7a6062c6bf9bac7216d1d'
readonly A79_TREE_SHA='812597c061ff6016ea0be5533e042b46d9834ba1'
readonly A79_TAG_OBJECT_SHA='91ad7d3e23da29f988cb44c307a6297801f8f3c8'
readonly A79_CHECKSUMS_SHA256='182fb4ab632bf38b150355c7d1380861dde56dcb890e95ea09ecf49dd3dd15a7'
readonly A79_AMD64_ARCHIVE_SHA256='0d0fed2d4c4d05491c462191db844de3d84668bc1cb57c071a0ca428d2866b43'
readonly A79_ARM64_ARCHIVE_SHA256='dbdeb8c01d7ab9612e09c28628791b7634968971f15f61ec21ddbeace97798ca'
readonly A79_LINUX_AMD64_ARCHIVE_SHA256='a17c338c1ec6297d1252130d14d740d8d414a3c6d2d4ba9f7997a31e85048233'
readonly A79_LINUX_ARM64_ARCHIVE_SHA256='d2760b6056974a5a1e7f5a423ab98c65ceba67b579315aec00dd3e1ebd0f733c'
readonly A79_AMD64_MANIFEST_SHA256='b63fe8541cd6173222c0b86893422eeb9301e66ef0f7fb48bacacb63b176af62'
readonly A79_ARM64_MANIFEST_SHA256='bc166f58234004ed062059462bc336aee99d5b2266f12edcdbf8af1183b3a845'
readonly A80_REPOSITORY='autopus-ai/autopus-adk' A81_TAG='v0.70.0' A81_VERSION='0.70.0'
# A80 shipped the same fifteen-asset set as A79 under the same owner, all
# measured from the immutable release 503388748. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A80_RELEASE_ID='503388748'
readonly A80_COMMIT_SHA='0895ac228325b6caf59752a2d35b20e74f3a3ddc'
readonly A80_TREE_SHA='6f87e9f048fde891db01944cb026a3a03c51aed4'
readonly A80_TAG_OBJECT_SHA='0ecc266b0a09a63219192799bb1da54868afde3d'
readonly A80_CHECKSUMS_SHA256='56bded49cffa25111bebb3d58822e0346c0adc71a552ad0704fa81fb13fdfde0'
readonly A80_AMD64_ARCHIVE_SHA256='cb22be0bb6e4a0c2e12b645af4fb5909a72f55fd6e23b7b73e9ebc7b53a12c43'
readonly A80_ARM64_ARCHIVE_SHA256='896be9df96e9c674e1cc1fed4912492991589a21bcca6597e1f7f6c243777c2e'
readonly A80_LINUX_AMD64_ARCHIVE_SHA256='a50d345fb7d998f2d62867f34cfd1fa0c77ff199c0c032661b9d74c3f5ada009'
readonly A80_LINUX_ARM64_ARCHIVE_SHA256='659b0a81241f1e09d5366ed5883083430032836c01abd2b7862b740671d41e55'
readonly A80_AMD64_MANIFEST_SHA256='3401fd9c49d7151af80d342c982230029e043874420e4ff78afe2585c0986b03'
readonly A80_ARM64_MANIFEST_SHA256='ef574fdbf4f5e8cb68b0ada534456330264bc5602486a9e4d97944feb4337467'
