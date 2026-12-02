# 📝 Changelog

All notable changes to **beaver-server-social** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Complete open-source documentation (`README.md`, `README_EN.md`, `LICENSE`, `LEGAL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`)

### Changed
- Consolidated circle and moment storage into a single `beaver_social` database; removed `MomentMysql` config and `MomentDB` connection.

## [3.0.4] - 2026-11-28

### Changed
- Aligned service version to `3.0.4` and documented optional value-added service boundary

## [3.0.1] - 2026-11-26

### Added
- Standalone single-process `social_api` (`:22100`) serving Circles and Moments with dual isolated MySQL databases (`beaver_circle`, `beaver_moment`)
- Unified `/beaver-social/api/social/<group>/v1/*` contract routes and `JwtS2s` (`social:internal`) verification
- Team-scoped S2S outbound integration with `beaver-server`
