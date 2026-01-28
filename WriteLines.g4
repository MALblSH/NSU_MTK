grammar WriteLines;

start
    : 'writeLines' '(' args ')' ';'
    ;

args
    : arg (',' arg)*
    ;

arg
    : vector
    | STRING
    | namedArg
    ;

vector
    : 'c' '(' vectorElements ')'
    ;

vectorElements
    : STRING (',' STRING)*
    ;

namedArg
    : ID '=' argValue
    ;

argValue
    : STRING
    | vector
    | ID
    ;

STRING
    : '"' ~["\r\n]* '"'
    ;

ID
    : [a-zA-Z_][a-zA-Z0-9_]*
    ;

WS
    : [ \t\r]+ -> skip
    ;