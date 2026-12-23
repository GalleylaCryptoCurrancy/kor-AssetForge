import React from 'react';
import { render } from '@testing-library/react-native';
import OfflineIndicator from '../components/OfflineIndicator';

describe('OfflineIndicator', () => {
  it('renders without crashing', () => {
    const { toJSON } = render(<OfflineIndicator />);
    expect(toJSON()).toBeDefined();
  });
});
