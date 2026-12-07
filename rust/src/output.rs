use std::collections::HashSet;
use std::path::{Path, PathBuf};
use std::{fs, io};

use percent_encoding::percent_decode_str;

/// The output of `nuxt generate`, such as `resources/nuxt/.output/public`.
#[derive(Debug)]
pub(crate) struct Output {
    root: PathBuf,
    /// The output's files outside debug mode, listed once, when the first request needs them.
    files: Option<HashSet<String>>,
}

impl Output {
    /// The output in `root`, listing its files once when `listed`, or looking on disk each time.
    pub(crate) fn new(root: PathBuf, listed: bool) -> Self {
        let files = listed.then(|| {
            let mut files = HashSet::new();
            // A missing output is an app without a build yet, which serves no files...
            let _ = list(&root, "", &mut files);
            files
        });

        Self { root, files }
    }

    /// The file at a request path that isn't a page, such as a script or an image.
    pub(crate) fn asset(&self, path: &str) -> Option<PathBuf> {
        let file = self.find(path)?;

        (file.extension().is_none_or(|extension| extension != "html")).then_some(file)
    }

    /// The page for a request path: the file itself, the directory's `index.html`, or the SPA
    /// shell, except for a missing build asset.
    pub(crate) fn page(&self, path: &str, shell: bool) -> Option<PathBuf> {
        let index = if path.is_empty() {
            "index.html".to_owned()
        } else {
            format!("{path}/index.html")
        };

        self.find(path).or_else(|| self.find(&index)).or_else(|| {
            if is_build_asset(path) || !shell {
                None
            } else {
                self.find("200.html")
            }
        })
    }

    fn find(&self, path: &str) -> Option<PathBuf> {
        let file = self.root.join(path);
        let exists = match &self.files {
            Some(files) => files.contains(path),
            None => !path.is_empty() && file.is_file(),
        };

        exists.then_some(file)
    }
}

fn list(directory: &Path, prefix: &str, files: &mut HashSet<String>) -> io::Result<()> {
    for entry in fs::read_dir(directory)? {
        let entry = entry?;
        let path = format!("{prefix}{}", entry.file_name().to_string_lossy());

        if entry.path().is_dir() {
            list(&entry.path(), &format!("{path}/"), files)?;
        } else {
            files.insert(path);
        }
    }

    Ok(())
}

/// A request path as a path in the output, such as `_nuxt/app.js`: percent-decoded, without `.`,
/// `..`, or empty segments, so it never leaves the output.
pub(crate) fn clean(path: &str) -> String {
    percent_decode_str(path)
        .decode_utf8_lossy()
        .split(['/', '\\'])
        .filter(|segment| !matches!(*segment, "" | "." | ".."))
        .collect::<Vec<_>>()
        .join("/")
}

/// The `Content-Type` of a file in the output, where the platform's table lacks it or differs.
pub(crate) fn content_type(path: &str) -> Option<&'static str> {
    match path.rsplit_once('.').map(|(_, extension)| extension) {
        Some("ico") => Some("image/x-icon"),
        Some("map") => Some("application/json"),
        Some("webmanifest") => Some("application/manifest+json"),
        _ => None,
    }
}

/// The `Cache-Control` of a file in the output, as Nitro sends it.
pub(crate) fn cache_control(path: &str) -> &'static str {
    if path.starts_with("_nuxt/builds/meta/") {
        "public, max-age=31536000, immutable"
    } else if path.starts_with("_nuxt/builds/") {
        "public, max-age=1, immutable"
    } else if is_build_asset(path) {
        "public, max-age=31536000, immutable"
    } else {
        "no-cache"
    }
}

fn is_build_asset(path: &str) -> bool {
    path == "_nuxt" || path.starts_with("_nuxt/")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn paths_are_decoded_and_cleaned() {
        assert_eq!(clean("/"), "");
        assert_eq!(clean("/_nuxt/app.js"), "_nuxt/app.js");
        assert_eq!(clean("//a/./b//c/"), "a/b/c");
        assert_eq!(clean("/../../etc/passwd"), "etc/passwd");
        assert_eq!(clean("/%2e%2e/%2E%2E/etc/passwd"), "etc/passwd");
        assert_eq!(clean("/a%2f..%2fb"), "a/b");
        assert_eq!(clean("/..%5c..%5cetc"), "etc");
        assert_eq!(clean("/caf%C3%A9"), "café");
    }

    #[test]
    fn cache_control_follows_nitro() {
        assert_eq!(
            cache_control("_nuxt/builds/meta/abc.json"),
            "public, max-age=31536000, immutable"
        );
        assert_eq!(
            cache_control("_nuxt/builds/latest.json"),
            "public, max-age=1, immutable"
        );
        assert_eq!(cache_control("_nuxt/app.js"), "public, max-age=31536000, immutable");
        assert_eq!(cache_control("favicon.ico"), "no-cache");
        assert_eq!(cache_control("_nuxtish/app.js"), "no-cache");
    }
}
