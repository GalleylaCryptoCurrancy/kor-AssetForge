import Share from 'react-native-share';

export interface ShareableContent {
  title: string;
  description?: string;
  url: string;
  imageUrl?: string;
}

export async function shareContent(content: ShareableContent) {
  return Share.open({
    title: content.title,
    subject: content.title,
    message: [content.title, content.description, content.url]
      .filter(Boolean)
      .join('\n'),
    url: content.imageUrl || content.url,
  });
}
