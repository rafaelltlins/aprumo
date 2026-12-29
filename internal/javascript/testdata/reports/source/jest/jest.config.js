module.exports = {
  reporters: ['default', ['jest-junit', {
    outputDirectory: 'TestResults', outputName: 'jest.xml',
    classNameTemplate: '{classname}', titleTemplate: '{title}',
    ancestorSeparator: ' > ', addFileAttribute: 'true',
  }]],
};
