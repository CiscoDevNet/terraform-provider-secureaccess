# Latest SBOM Files

This directory contains the Software Bill of Materials (SBOM) for the most recent release of terraform-provider-secureaccess.

## Files

- `sbom.spdx.json` - SBOM in SPDX 2.3 format (ISO/IEC 5962:2021)
- `sbom.cyclonedx.json` - SBOM in CycloneDX format (OWASP)

## Maintenance

These files are **automatically updated** after each release by the GitHub Actions workflow. The `update-sbom-in-repo` job:

1. Downloads SBOM files generated during the release
2. Copies them to this directory
3. Updates version metadata in this README
4. Commits and pushes changes to the main branch

Typically, these files are updated within 2-3 minutes of a release being published.

### Manual Update (If Automation Fails)

If the automated update fails, you can regenerate the files from the release tag with [Syft](https://github.com/anchore/syft):

```bash
# Set the new version
VERSION=v1.0.0  # Replace with actual new version

# Generate the SBOM files from the tagged source
git checkout ${VERSION}
syft scan dir:. -o spdx-json=sbom.spdx.json --source-name terraform-provider-secureaccess --source-version ${VERSION}
syft scan dir:. -o cyclonedx-json=sbom.cyclonedx.json --source-name terraform-provider-secureaccess --source-version ${VERSION}
git checkout main

# Copy to the version-specific and sbom/latest/ directories
mkdir -p sbom/${VERSION}
cp sbom.spdx.json sbom.cyclonedx.json sbom/${VERSION}/
mv sbom.spdx.json sbom.cyclonedx.json sbom/latest/

# Update this README with version information, then commit and push
git add sbom/
git commit -m "chore: update SBOM to ${VERSION}"
git push
```

## Current Version

**Provider Version**: v2.0.0-beta.0
**Generated**: 2026-12-23
**Syft Version**: v1.57.2

## Usage

For usage instructions and examples, see [SBOM.md](../../SBOM.md) in the repository root.

## Historical Versions

All version-specific SBOMs are stored in the repository at `sbom/{version}/`:
- Browse all versions: https://github.com/CiscoDevNet/terraform-provider-secureaccess/tree/main/sbom
- Example: `sbom/v1.0.0/sbom.spdx.json`
