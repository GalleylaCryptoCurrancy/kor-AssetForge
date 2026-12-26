import React, { useState } from 'react';
import { Alert, StyleSheet, Text, TouchableOpacity } from 'react-native';
import { shareContent, ShareableContent } from '../utils/share';
import { useHaptics } from '../hooks/useHaptics';

export default function ShareButton({ content }: { content: ShareableContent }) {
  const [sharing, setSharing] = useState(false);
  const haptics = useHaptics();

  const handleShare = async () => {
    haptics.trigger('selection');
    setSharing(true);
    try {
      await shareContent(content);
    } catch (error: any) {
      if (error?.message !== 'User did not share') {
        Alert.alert('Unable to share', 'Please try sharing again.');
      }
    } finally {
      setSharing(false);
    }
  };

  return (
    <TouchableOpacity
      style={styles.button}
      onPress={handleShare}
      disabled={sharing}
      accessibilityRole="button"
      accessibilityLabel="Share"
    >
      <Text style={styles.text}>{sharing ? 'Sharing...' : 'Share'}</Text>
    </TouchableOpacity>
  );
}

const styles = StyleSheet.create({
  button: {
    backgroundColor: '#fff',
    borderColor: '#007AFF',
    borderRadius: 8,
    borderWidth: 1,
    padding: 16,
    alignItems: 'center',
  },
  text: { color: '#007AFF', fontSize: 16, fontWeight: 'bold' },
});
