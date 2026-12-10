#!/usr/bin/env bash
# The A57 onward predecessor pins, moved here unchanged and in source order
# from verify-public-key-lineage-coordinates.sh when that file reached the
# 300-line source limit and verify-public-key-lineage-shipped-pins.sh (A31
# through A56) had no room left for another block. The lineage verifier
# sources this helper right after that one and before the coordinates helper.
# The A<n>_REPOSITORY/TAG/VERSION lines stay in the coordinates file.
# Published pins are never rewritten; later carries append here.
# A57 shipped the same fifteen-asset set as A56 under the same owner, all
# measured from the immutable release 473034595. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A57_RELEASE_ID='473034595'
readonly A57_COMMIT_SHA='b14de2a283d806df6acc4889c10d2b948cf39e74'
readonly A57_TREE_SHA='7ded944dfe7f65ffe7ac885fdf5e643f7758d1d2'
readonly A57_TAG_OBJECT_SHA='0ded1326347d606a204df3ab24a84deb3a58fa32'
readonly A57_CHECKSUMS_SHA256='c1f8086dd7e00d6a7d64a9356f75f3ebc3167a157a7721c366a9de556f389160'
readonly A57_AMD64_ARCHIVE_SHA256='556a10d906966ff9b1b0047bf959fda60ac921a5dc85c546661a09b8946df859'
readonly A57_ARM64_ARCHIVE_SHA256='37397913c297fca0715bf4f89ddb51a9166ece610426d968dea9279cb1174cd7'
readonly A57_LINUX_AMD64_ARCHIVE_SHA256='72d3d1bc2fa36a1fd6661fa66f8ff270d38bd737179a8bffe45cb24f2fb7fbbd'
readonly A57_LINUX_ARM64_ARCHIVE_SHA256='508b48c48720d52fd0497f49c21898137f6013585804d58e82c469f6aebf533c'
readonly A57_AMD64_MANIFEST_SHA256='22b67a00d619a23318fa7de6cde0080eaebdef575d7207446d6838ffe77bcf47'
readonly A57_ARM64_MANIFEST_SHA256='ad0be1551f9daf7dea10cb57ba9a2203dcab95fcf7832ee813b00abbc8a4586b'
# A58 shipped the same fifteen-asset set as A57 under the same owner, all
# measured from the immutable release 474608716. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A58_RELEASE_ID='474608716'
readonly A58_COMMIT_SHA='069d4de37fc063cdfe05eb78475e44a273c662e3'
readonly A58_TREE_SHA='c705dfafbbd32ca634e9b140ced7d3d3db6595a9'
readonly A58_TAG_OBJECT_SHA='7fb7f8111a6af995c73565b3d86ba60978a10e01'
readonly A58_CHECKSUMS_SHA256='72e8958679ef5c08fc315c8eab24171ce00114ef50a4f14f0532f6f7c21bc397'
readonly A58_AMD64_ARCHIVE_SHA256='b31770a765205c8c7df5e71c4980d9dcad3ce7e6516b6f18817c1f032ce71533'
readonly A58_ARM64_ARCHIVE_SHA256='c0696a3969cc422f2536e4a8c1b3844be9e45ad686291c2263e7131b803e81a4'
readonly A58_LINUX_AMD64_ARCHIVE_SHA256='53f5d9d5fed0494fcca8cae905b23de885f0fde1dfc86f02f39cd1c1572c2f1d'
readonly A58_LINUX_ARM64_ARCHIVE_SHA256='f404c6211eaf0e54d7b97f7087cb3868fb923888c3c634ac76a6b59f1dace8ff'
readonly A58_AMD64_MANIFEST_SHA256='8178093bb41557cf146f8ec01b291ac0cd7064bbad989badbe2477c4999b4ca5'
readonly A58_ARM64_MANIFEST_SHA256='3a922121f9c2bb6f118abc327542c20f24ce39ba034a52d20836765c3d1aa88b'
# A59 shipped the same fifteen-asset set as A58 under the same owner, all
# measured from the immutable release 475597271. The two manifest digests come
# from inside the darwin archives, where the companion manifest travels.
readonly A59_RELEASE_ID='475597271'
readonly A59_COMMIT_SHA='35c21b0210798931ebbbae8b950594d9906f9c97'
readonly A59_TREE_SHA='a98040b44efbab0f4a9b85814712a36621a65cf9'
readonly A59_TAG_OBJECT_SHA='e55ba8d0f538f2fdda6305b80862c95173fcb244'
readonly A59_CHECKSUMS_SHA256='87423a2bb361a707d1c2b0589c15acc786a038f7e1a5672c3ebea75aec44411b'
readonly A59_AMD64_ARCHIVE_SHA256='cde2cb6e95f05a5e2b0d7e7cadabc75871b7201c07e51a71da6287c46140d0a1'
readonly A59_ARM64_ARCHIVE_SHA256='7f59994fc7e652022a38d3ebb2d29a89a40440fccc5d1197862a504c6df44050'
readonly A59_LINUX_AMD64_ARCHIVE_SHA256='218523f5b3aad74b57bb852d46b604452ab5e17a51244e373bf9596b36d651b4'
readonly A59_LINUX_ARM64_ARCHIVE_SHA256='34f0f21bf84db68b18ac0ce8ba34c9ddd1c025cc6f9afe753237cf987f4503ed'
readonly A59_AMD64_MANIFEST_SHA256='698415cdbfde0d9894ff9b132cd08984255f68f86b28a60ca398365ee3ee0308'
readonly A59_ARM64_MANIFEST_SHA256='0b8ef3f158a75e28083e274b791bd56eff5080ca6992b3d260bf371110e45095'
