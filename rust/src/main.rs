//! Native TANGEUL code generation and `tangdown check custom [PATH]` for Rust: checks the Rust host functions
//! (rule and do) under PATH against the tangine function contract, as Go's
//! Native TANGEUL code generation and `tangdown check custom` checks Go host functions. Only syn reads the
//! sources: nothing is built or run.

mod check;
mod codes;
mod diag;
mod funcs;
mod generate;
mod io;
mod paths;
mod source;
mod walk;

use std::any::Any;
use std::backtrace::Backtrace;
use std::io::Write;
use std::panic;
use std::path::Path;
use std::process::ExitCode;
use std::sync::Mutex;

const USAGE: &str = "Usage:
  tangdown gen PATH [-t rust] [-o OUT]
  tangdown check custom [PATH]

Generate a Rust module from a .tangdown.md file or package directory.
The target defaults to rust and the output defaults to stdout.

Check the Rust host functions (rule and do) under PATH (\".\" when omitted)
against the tangine function contract: Rust syntax (syn), the
pub static FUNCS: LazyLock<Registry> registration of each module folder
(every public rule or do function registered, every entry a rule or do
function of the folder, usage valid) and the target's own rule. The target
is decided by the nearest Cargo.toml at or above PATH, with no flag: the
package tangstd may not access a database (TSV-012, TSV-013); any other
code is custom and may not do I/O (TSV-011).

Every diagnostic is one line on stdout, sorted by file, line, column and
code, followed by a count:

  file:line:col: CODE [level]: message
  check N, lint M

Exit status: 0 without check diagnostics, 1 with check diagnostics or an
unreadable PATH, 2 on a usage error, 3 on an internal error.
";

/// What the arguments ask for.
enum Command {
    Help,
    CheckCustom(String),
    Generate(generate::Options),
}

/// Reads the arguments (without the program name). Err is a usage error.
fn parse_args(args: &[String]) -> Result<Command, String> {
    if args.first().is_some_and(|s| s == "gen") && !args.iter().any(|s| s == "--help" || s == "-h")
    {
        return generate::options(&args[1..]).map(Command::Generate);
    }
    let mut pos = Vec::new();
    let mut flags_done = false;
    for a in args {
        if !flags_done && a == "--" {
            flags_done = true;
        } else if !flags_done && (a == "-h" || a == "--help") {
            return Ok(Command::Help);
        } else if !flags_done && a.starts_with('-') && a != "-" {
            return Err(format!("unknown flag: {a}"));
        } else {
            pos.push(a.as_str());
        }
    }
    match pos.as_slice() {
        [] | ["check"] => Ok(Command::Help),
        ["check", "custom", rest @ ..] => match rest {
            [] => Ok(Command::CheckCustom(".".into())),
            [p] => Ok(Command::CheckCustom(p.to_string())),
            _ => Err(format!("accepts at most 1 arg(s), received {}", rest.len())),
        },
        ["check", other, ..] => Err(format!("unknown command \"{other}\" for \"tangdown check\"")),
        [other, ..] => Err(format!("unknown command \"{other}\" for \"tangdown\"")),
    }
}

/// Runs `check custom` on path: the diagnostics and the count on out; an
/// unreadable path or check diagnostics give 1 with the reason on err.
fn run_check_custom(path: &str, out: &mut dyn Write, err: &mut dyn Write) -> i32 {
    let p = Path::new(path);
    match std::fs::metadata(p) {
        Err(e) => {
            let _ = writeln!(err, "{path}: {e}");
            return 1;
        }
        Ok(m) if !m.is_dir() => {
            let _ = writeln!(err, "{path}: not a folder");
            return 1;
        }
        Ok(_) => {}
    }
    let diags = check::check_dir(p);
    for d in &diags {
        let _ = writeln!(out, "{d}");
    }
    let (checks, lints) = diag::counts(&diags);
    let _ = writeln!(out, "check {checks}, lint {lints}");
    if checks > 0 {
        let _ = writeln!(err, "{path}: {checks} check diagnostics");
        return 1;
    }
    0
}

/// Runs tangdown on args and returns the exit status.
fn execute(args: &[String], out: &mut dyn Write, err: &mut dyn Write) -> i32 {
    match parse_args(args) {
        Ok(Command::Help) => {
            let _ = write!(out, "{USAGE}");
            0
        }
        Ok(Command::Generate(opt)) => match generate::run(opt, out) {
            Ok(()) => 0,
            Err(e) => {
                let _ = writeln!(err, "Error: {e}");
                1
            }
        },
        Ok(Command::CheckCustom(path)) => run_check_custom(&path, out, err),
        Err(msg) => {
            let _ = write!(err, "Error: {msg}\n{USAGE}");
            2
        }
    }
}

/// The message and stack of the last panic, kept by the panic hook.
static PANIC: Mutex<Option<String>> = Mutex::new(None);

/// Runs f; a panic in it is a tangdown bug, reported on err as
/// "tangdown: internal error" with its stack, giving 3.
fn guard(f: impl FnOnce() -> i32, err: &mut dyn Write) -> i32 {
    panic::set_hook(Box::new(|info| {
        let msg = match info.payload().downcast_ref::<&str>() {
            Some(s) => s.to_string(),
            None => info
                .payload()
                .downcast_ref::<String>()
                .cloned()
                .unwrap_or_else(|| info.to_string()),
        };
        let text = format!("{msg}\n{}", Backtrace::force_capture());
        if let Ok(mut p) = PANIC.lock() {
            *p = Some(text);
        }
    }));
    let r = panic::catch_unwind(panic::AssertUnwindSafe(f));
    let _ = panic::take_hook();
    match r {
        Ok(code) => code,
        Err(payload) => {
            let text = PANIC
                .lock()
                .ok()
                .and_then(|mut p| p.take())
                .unwrap_or_else(|| payload_text(&payload));
            let _ = writeln!(
                err,
                "tangdown: internal error (please report this bug): {text}"
            );
            3
        }
    }
}

fn payload_text(p: &Box<dyn Any + Send>) -> String {
    p.downcast_ref::<&str>()
        .map(|s| s.to_string())
        .or_else(|| p.downcast_ref::<String>().cloned())
        .unwrap_or_default()
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let mut out = std::io::stdout().lock();
    let mut err = std::io::stderr();
    let code = guard(
        || execute(&args, &mut out, &mut std::io::stderr()),
        &mut err,
    );
    let _ = out.flush();
    ExitCode::from(code as u8)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn run(args: &[&str]) -> (i32, String, String) {
        let args: Vec<String> = args.iter().map(|s| s.to_string()).collect();
        let (mut out, mut err) = (Vec::new(), Vec::new());
        let code = execute(&args, &mut out, &mut err);
        (
            code,
            String::from_utf8(out).unwrap(),
            String::from_utf8(err).unwrap(),
        )
    }

    #[test]
    fn usage_errors_exit_2_with_the_usage() {
        for (args, msg) in [
            (
                vec!["check", "custom", "a", "b"],
                "Error: accepts at most 1 arg(s), received 2\n",
            ),
            (
                vec!["check", "md"],
                "Error: unknown command \"md\" for \"tangdown check\"\n",
            ),
            (vec!["gen"], "Error: missing input path\n"),
            (
                vec!["check", "custom", "--std"],
                "Error: unknown flag: --std\n",
            ),
        ] {
            let (code, out, err) = run(&args);
            assert_eq!(code, 2, "{args:?}");
            assert!(out.is_empty());
            assert!(err.starts_with(msg) && err.contains("Usage:"), "{err}");
        }
    }

    #[test]
    fn help_exits_0() {
        for args in [
            vec![],
            vec!["check"],
            vec!["check", "custom", "-h"],
            vec!["--help"],
        ] {
            let (code, out, err) = run(&args);
            assert_eq!((code, err.as_str()), (0, ""), "{args:?}");
            assert!(out.starts_with("Usage:"));
        }
    }

    #[test]
    fn a_missing_or_file_path_exits_1() {
        let (code, out, err) = run(&["check", "custom", "/no/such/folder"]);
        assert_eq!(code, 1);
        assert!(
            out.is_empty() && err.starts_with("/no/such/folder: "),
            "{err}"
        );
        let file = concat!(env!("CARGO_MANIFEST_DIR"), "/Cargo.toml");
        let (code, _, err) = run(&["check", "custom", file]);
        assert_eq!((code, err), (1, format!("{file}: not a folder\n")));
    }

    #[test]
    fn a_panic_is_an_internal_error_exiting_3() {
        let mut err = Vec::new();
        let code = guard(|| panic!("boom"), &mut err);
        let err = String::from_utf8(err).unwrap();
        assert_eq!(code, 3);
        assert!(
            err.starts_with("tangdown: internal error (please report this bug): boom\n"),
            "{err}"
        );
        let mut err = Vec::new();
        assert_eq!(guard(|| 1, &mut err), 1);
        assert!(err.is_empty());
    }
}
