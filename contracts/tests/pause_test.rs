#[cfg(test)]
mod test {
    use kor_assetforge_contracts::asset_token::{AssetToken, AssetTokenClient, BatchTransferEntry};
    use kor_assetforge_contracts::emergency_control::{EmergencyControl, EmergencyControlClient};
    use soroban_sdk::testutils::{Address as _, Events, Ledger};
    use soroban_sdk::{Address, Env, String, Symbol, Vec};

    fn setup() -> (Env, AssetTokenClient<'static>, Address, Address) {
        let env = Env::default();
        env.mock_all_auths();

        let admin = Address::generate(&env);

        let ec_id = env.register_contract(None, EmergencyControl);
        let ec_client = EmergencyControlClient::new(&env, &ec_id);
        ec_client.initialize(&admin);

        let at_id = env.register_contract(None, AssetToken);
        let at_client = AssetTokenClient::new(&env, &at_id);
        at_client.initialize(
            &admin,
            &String::from_str(&env, "Test Asset"),
            &String::from_str(&env, "TST"),
            &7,
            &10_000,
        );

        (env, at_client, admin, ec_id)
    }

    #[test]
    fn test_pause_and_unpause_lifecycle() {
        let (env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&env);

        assert!(!client.is_paused());

        client.pause(&admin);
        assert!(client.is_paused());

        // Transfer is blocked while paused
        let transfer_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.transfer(&admin, &recipient, &100, &1, &ec_id);
        }));
        assert!(transfer_res.is_err());

        // Batch transfer is blocked while paused
        let batch = Vec::from_array(
            &env,
            [BatchTransferEntry {
                to: recipient.clone(),
                amount: 50,
            }],
        );
        let batch_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.batch_transfer(&admin, &batch, &1, &ec_id);
        }));
        assert!(batch_res.is_err());

        // Mint is blocked while paused
        let mint_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.mint(&recipient, &100, &1, &ec_id);
        }));
        assert!(mint_res.is_err());

        client.unpause(&admin);
        assert!(!client.is_paused());

        // Transfers resume after unpause
        client.transfer(&admin, &recipient, &100, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 100);
    }

    #[test]
    fn test_pause_emits_events() {
        let (env, client, admin, _ec_id) = setup();

        client.pause(&admin);
        let events = env.events().all();
        assert!(!events.is_empty());

        client.unpause(&admin);
        let events_after = env.events().all();
        assert!(events_after.len() > events.len());
        let _ = Symbol::new(&env, "Paused");
        let _ = Symbol::new(&env, "Unpaused");
    }

    #[test]
    fn test_admin_operations_still_work_when_paused() {
        let (env, client, admin, _ec_id) = setup();
        let user = Address::generate(&env);

        client.pause(&admin);
        assert!(client.is_paused());

        // Admin compliance and governance operations remain operational while paused
        client.set_whitelist_enforcement(&admin, &true);
        client.add_to_whitelist(&admin, &user);
        assert!(client.is_whitelisted(&user));

        client.add_to_blacklist(&admin, &user);
        assert!(client.is_blacklisted(&user));

        client.emergency_freeze_account(&admin, &user);
        assert!(client.is_frozen(&user));

        client.set_concentration_limit(&admin, &2500);
        assert_eq!(client.get_concentration_limit(), Some(2500));
    }

    #[test]
    fn test_pause_requires_multisig_when_configured() {
        let (env, client, admin, _ec_id) = setup();
        let multisig = Address::generate(&env);
        let unauthorized = Address::generate(&env);

        // Unauthorized caller cannot pause
        let unauth_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.pause(&unauthorized);
        }));
        assert!(unauth_res.is_err());

        // Configure multi-sig
        client.set_multisig(&admin, &multisig);

        // Direct admin is now rejected; only multi-sig can pause/unpause
        let admin_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.pause(&admin);
        }));
        assert!(admin_res.is_err());

        client.pause(&multisig);
        assert!(client.is_paused());

        client.unpause(&multisig);
        assert!(!client.is_paused());
    }

    #[test]
    fn test_unpause_timelock_prevents_immediate_repause() {
        let (env, client, admin, _ec_id) = setup();

        env.ledger().with_mut(|li| {
            li.timestamp = 1_000;
        });

        client.pause(&admin);
        client.unpause(&admin);

        // Immediate re-pause within default cooldown (3600s) must fail
        let repause_res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.pause(&admin);
        }));
        assert!(repause_res.is_err());

        // Advance past cooldown and verify pause succeeds
        env.ledger().with_mut(|li| {
            li.timestamp = 1_000 + 3_600;
        });
        client.pause(&admin);
        assert!(client.is_paused());
    }
}
