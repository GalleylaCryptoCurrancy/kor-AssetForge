extern crate kor_assetforge_contracts;

use kor_assetforge_contracts::asset_token::{AssetToken, AssetTokenClient};
use soroban_sdk::testutils::Address as _;
use soroban_sdk::{Address, Env, String};

fn setup() -> (Env, Address, AssetTokenClient) {
    let env = Env::default();
    env.mock_all_auths();
    let admin = Address::generate(&env);
    let contract_id = env.register_contract(None, AssetToken);
    let client = AssetTokenClient::new(&env, &contract_id);
    client.initialize(
        &admin,
        &String::from_str(&env, "Asset"),
        &String::from_str(&env, "AST"),
        &6,
        &1_000,
    );
    (env, admin, client)
}

#[test]
#[should_panic(expected = "amount must be positive")]
fn mint_rejects_zero_amount() {
    let (env, _admin, client) = setup();
    let to = Address::generate(&env);
    let emergency_control = Address::generate(&env);
    client.mint(&to, &0, &1, &emergency_control);
}

#[test]
#[should_panic(expected = "amount must be positive")]
fn mint_rejects_negative_amount() {
    let (env, _admin, client) = setup();
    let to = Address::generate(&env);
    let emergency_control = Address::generate(&env);
    client.mint(&to, &-1, &1, &emergency_control);
}
