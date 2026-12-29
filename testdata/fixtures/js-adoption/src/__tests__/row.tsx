import { render } from './render';

type Case<T> = { value: T; want: Array<Array<T>> };

describe('Row 1', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 0, want: [[0]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 1');
});

describe('Row 2', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 1, want: [[1]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 2');
});

describe('Row 3', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 2, want: [[2]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 3');
});

describe('Row 4', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 3, want: [[3]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 4');
});

describe('Row 5', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 4, want: [[4]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 5');
});

describe('Row 6', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 5, want: [[5]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 6');
});

describe('Row 7', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 6, want: [[6]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 7');
});

describe('Row 8', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 7, want: [[7]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 8');
});

describe('Row 9', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 8, want: [[8]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 9');
});

describe('Row 10', () => {
  const names = ['a', 'b'];
  names.forEach((name) => it(`shows ${name}`, () => { render(<Row<string> name={name}>it's {'here'}</Row>); }));
  it.each<Case<number>>([{ value: 9, want: [[9]] }])('counts $value', ({ value }) => { check(value); });
  it.each`a | b
  ${1} | ${2}`('adds $a', ({ a }) => { check(a); });
  it('has no title clash', () => { const f = <T,>(x: T) => x; f(1); });
  it.todo('is finished 10');
});
