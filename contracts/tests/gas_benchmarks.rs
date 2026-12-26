use std::{fs, path::Path};

#[test]
fn gas_thresholds_are_documented_for_major_operations() {
    let manifest_dir = Path::new(env!("CARGO_MANIFEST_DIR"));
    let raw = fs::read_to_string(manifest_dir.join("gas_thresholds.json"))
        .expect("contracts/gas_thresholds.json must exist");
    let thresholds: serde_json::Value =
        serde_json::from_str(&raw).expect("gas_thresholds.json must be valid JSON");
    for operation in [
        "initialize",
        "mint",
        "transfer",
        "create_listing",
        "purchase",
        "cancel_listing",
    ] {
        assert!(
            thresholds.get(operation).and_then(|v| v.as_u64()).is_some(),
            "missing threshold for {operation}"
        );
    }
}
