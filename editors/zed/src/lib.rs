use zed_extension_api as zed;

struct Nutria;

impl zed::Extension for Nutria {
    fn new() -> Self {
        Self
    }

    fn language_server_command(
        &mut self,
        _id: &zed::LanguageServerId,
        worktree: &zed::Worktree,
    ) -> zed::Result<zed::Command> {
        let command = worktree.which("nutria").ok_or_else(|| {
            "Build nutria and add it to PATH, or configure lsp.nutria.binary in Zed.".to_owned()
        })?;
        Ok(zed::Command {
            command,
            args: vec!["--lsp".into()],
            env: Default::default(),
        })
    }
}

zed::register_extension!(Nutria);
