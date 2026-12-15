# Security policy

## Reporting a problem

Please report security problems privately, not in a public issue. Use GitHub's private
vulnerability reporting: open the repository's **Security** tab and choose **Report a
vulnerability**
(<https://github.com/rafaelltlins/aprumo/security/advisories/new>).

Include, if you can:

- the Aprumo version (`aprumo version`) and your operating system;
- what an attacker could do, and the steps or a minimal repository that shows it;
- whether the problem is in the program, in the release files (`SHA256SUMS`, archives) or in the
  install instructions.

Do not include code or data you are not allowed to share. A minimal reproduction is enough.

You will get an answer through the report. Aprumo is maintained by one person, so please allow a
few days.

## Supported versions

Fixes go into a new release of the latest minor version. Older versions do not get fixes;
upgrade to the latest release. When a published release has a serious security defect, it is
marked as yanked, as the [versioning policy](docs/versioning.md) describes.

## Scope

Aprumo only reads the repository it audits and writes nothing but the JSON report you ask for.
Releases are checked with SHA-256 checksums; they are not signed (see the
[roadmap](docs/roadmap.md)).
