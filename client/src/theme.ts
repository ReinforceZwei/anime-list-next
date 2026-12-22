import { createTheme, Switch } from '@mantine/core'

export const theme = createTheme({
  primaryColor: 'grape',
  // primaryShade: 1,
  autoContrast: true,
  components: {
    Switch: Switch.extend({
      defaultProps: {
        withThumbIndicator: false,
      },
      styles: (_theme, { labelPosition }) =>
        labelPosition === 'left'
          ? {
              root: { width: '100%' },
              body: {
                width: '100%',
                justifyContent: 'space-between',
              },
              labelWrapper: { flex: 1, minWidth: 0 },
              track: { flexShrink: 0 },
            }
          : {},
    }),
  },
})
