import React, { useCallback } from 'react';
import { Alert, StyleSheet, Text, View } from 'react-native';
import { useOffline } from '../hooks/useOffline';
import { FlushResult } from '../services/storage';

export default function OfflineIndicator() {
  const onSynced = useCallback((result: FlushResult) => {
    if (result.rejected.length > 0) {
      Alert.alert(
        'Some offline changes were not applied',
        `${result.rejected.length} queued action(s) were rejected by the server.`,
      );
    }
  }, []);
  const { isOffline } = useOffline(onSynced);

  if (!isOffline) return null;
  return (
    <View style={styles.banner} accessibilityRole="alert" accessibilityLiveRegion="polite">
      <Text style={styles.text}>You are offline. Showing saved data; changes will sync when you reconnect.</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  banner: {
    backgroundColor: '#5f6368',
    paddingVertical: 8,
    paddingHorizontal: 12,
  },
  text: {
    color: '#fff',
    fontSize: 13,
    textAlign: 'center',
  },
});
