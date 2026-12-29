module.exports = {
  reporters: ['default', ['jest-junit', { outputDirectory: 'TestResults', outputName: 'default.xml' }]],
};
