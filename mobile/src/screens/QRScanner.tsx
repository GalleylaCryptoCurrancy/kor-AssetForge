import React, { useState } from 'react';
import {
  Alert,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { RNCamera } from 'react-native-camera';
import QRCode from 'react-native-qrcode-svg';
import { parseQRPayload } from '../utils/qr-parser';
import { useHaptics } from '../hooks/useHaptics';

export default function QRScanner({ navigation }) {
  const [scanned, setScanned] = useState(false);
  const [cameraError, setCameraError] = useState<string | null>(null);
  const [shareValue, setShareValue] = useState('');
  const haptics = useHaptics();

  const handleScan = ({ data }: { data: string }) => {
    if (scanned) return;
    setScanned(true);
    haptics.trigger('selection');
    const payload = parseQRPayload(data);

    if (payload.type === 'asset') {
      navigation.navigate('Browse', {
        screen: 'Detail',
        params: { assetId: payload.id },
      });
      return;
    }

    if (payload.type === 'wallet') {
      navigation.navigate('Trade', {
        recipient: payload.address,
      });
      return;
    }

    haptics.trigger('notificationWarning');
    Alert.alert(
      'Unsupported QR code',
      'This code is not an AssetForge asset or wallet address.',
      [{ text: 'Scan again', onPress: () => setScanned(false) }],
    );
  };

  return (
    <ScrollView style={styles.container}>
      <View style={styles.cameraContainer}>
        <RNCamera
          style={styles.camera}
          captureAudio={false}
          onBarCodeRead={handleScan}
          onMountError={(error) =>
            setCameraError(error.nativeEvent?.message || 'Camera unavailable')
          }
          notAuthorizedView={
            <View style={styles.message}>
              <Text style={styles.messageText}>
                Camera permission is required to scan QR codes.
              </Text>
            </View>
          }
          pendingAuthorizationView={
            <View style={styles.message}>
              <Text style={styles.messageText}>Requesting camera permission...</Text>
            </View>
          }
        >
          <View style={styles.scannerFrame} />
        </RNCamera>
      </View>
      {cameraError && <Text style={styles.error}>{cameraError}</Text>}
      {scanned && (
        <TouchableOpacity style={styles.reset} onPress={() => setScanned(false)}>
          <Text style={styles.resetText}>Scan again</Text>
        </TouchableOpacity>
      )}

      <View style={styles.generator}>
        <Text style={styles.title}>QR Code Generator</Text>
        <TextInput
          style={styles.input}
          value={shareValue}
          onChangeText={setShareValue}
          placeholder="assetforge://asset/123 or wallet address"
          autoCapitalize="none"
        />
        {shareValue ? (
          <View style={styles.qr}>
            <QRCode value={shareValue} size={180} />
          </View>
        ) : null}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: '#f8f8f8' },
  cameraContainer: { height: 320, backgroundColor: '#000' },
  camera: { flex: 1 },
  scannerFrame: {
    alignSelf: 'center',
    borderColor: '#fff',
    borderRadius: 12,
    borderWidth: 2,
    height: 220,
    marginTop: 50,
    width: 220,
  },
  message: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  messageText: { color: '#fff', padding: 20, textAlign: 'center' },
  error: { color: '#d32f2f', padding: 12, textAlign: 'center' },
  reset: {
    backgroundColor: '#007AFF',
    borderRadius: 8,
    margin: 16,
    padding: 14,
  },
  resetText: { color: '#fff', fontSize: 16, fontWeight: 'bold', textAlign: 'center' },
  generator: { backgroundColor: '#fff', marginTop: 12, padding: 20 },
  title: { fontSize: 18, fontWeight: 'bold', marginBottom: 12 },
  input: { borderColor: '#ddd', borderRadius: 8, borderWidth: 1, padding: 12 },
  qr: { alignItems: 'center', marginTop: 20 },
});
