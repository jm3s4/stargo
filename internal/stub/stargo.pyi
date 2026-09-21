"""
stargo.pyi - Complete Python type definitions for StarGo's Starlark standard library.
"""

from typing import (
    Any,
    Callable,
    Dict,
    Iterator,
    List,
    Optional,
    Sequence,
    Tuple,
    Union,
    overload,
)

# -----------------------------------------------------------------------------
# RequestContext
# -----------------------------------------------------------------------------

class RequestContext:
    """Incoming request context container passed to Starlark route handlers."""
    method: str
    path: Dict[str, Any]
    query: Dict[str, Any]
    headers: Dict[str, str]
    body: Any
    files: Dict[str, Any]
    timestamp: int
    now: str

    def bearer_token(self) -> Optional[str]:
        """Extract and trim the bearer token string from the Authorization header."""
        ...

    def basic_auth(self) -> Tuple[str, str, bool]:
        """Extract and decode RFC 7617 Basic Authentication credentials as (user, pass, ok)."""
        ...

# -----------------------------------------------------------------------------
# @std//route.star
# -----------------------------------------------------------------------------

class Router:
    """Manages an isolated collection of route endpoints and middlewares."""
    def get(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def post(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def put(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def patch(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def delete(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def use(self, middleware: Callable[..., Any]) -> None: ...

class App:
    """Root application router supporting sub-router mounts and global middlewares."""
    def mount(self, prefix: str, router: Router) -> None: ...
    def use(self, middleware: Callable[..., Any]) -> None: ...
    def get(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def post(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def put(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def patch(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...
    def delete(
        self,
        path: str,
        handler: Callable[[RequestContext], Any],
        input: Optional[Dict[str, Any]] = None,
        output: Optional[Dict[int, Any]] = None,
        summary: str = "",
        tag: str = "",
        security: Optional[List[Dict[str, List[str]]]] = None,
        mcp: Optional[Any] = None,
    ) -> None: ...

class _RouteModule(Router): ...
class _RouterModule:
    def new(self) -> Router: ...
class _AppModule:
    def new(self) -> App: ...

route: _RouteModule
router: _RouterModule
app: _AppModule

# -----------------------------------------------------------------------------
# @std//schema.star
# -----------------------------------------------------------------------------

class Schema: ...

class _SchemaModule:
    def string(
        self,
        min_len: Optional[int] = None,
        max_len: Optional[int] = None,
        format: Optional[str] = None,
        pattern: Optional[str] = None,
        enum: Optional[List[str]] = None,
        default: Optional[str] = None,
        description: str = "",
    ) -> Schema: ...
    def int(
        self,
        min: Optional[int] = None,
        max: Optional[int] = None,
        multiple_of: Optional[int] = None,
        enum: Optional[List[int]] = None,
        default: Optional[int] = None,
        description: str = "",
    ) -> Schema: ...
    def float(
        self,
        min: Optional[float] = None,
        max: Optional[float] = None,
        multiple_of: Optional[float] = None,
        default: Optional[float] = None,
        description: str = "",
    ) -> Schema: ...
    def bool(self, default: Optional[bool] = None, description: str = "") -> Schema: ...
    def any(self, description: str = "") -> Schema: ...
    @overload
    def object(
        self,
        name: str,
        properties: Dict[str, Any],
        required: Optional[List[str]] = None,
        description: str = "",
    ) -> Schema: ...
    @overload
    def object(
        self,
        properties: Dict[str, Any],
        required: Optional[List[str]] = None,
        description: str = "",
    ) -> Schema: ...
    def list(
        self,
        item_schema: Any,
        min_items: Optional[int] = None,
        max_items: Optional[int] = None,
        unique_items: bool = False,
        description: str = "",
    ) -> Schema: ...
    def record(self, value_schema: Any, description: str = "") -> Schema: ...
    def union(self, *schemas: Any, description: str = "") -> Schema: ...
    def file(
        self,
        max_size: Union[str, int] = "5MB",
        allowed_types: Optional[List[str]] = None,
        description: str = "",
    ) -> Schema: ...

s: _SchemaModule
schema: _SchemaModule

# -----------------------------------------------------------------------------
# @std//problem.star
# -----------------------------------------------------------------------------

class Problem:
    status: int
    title: str
    detail: str
    type: str
    instance: str

class _ProblemModule:
    def new(
        self,
        status: int,
        detail: Optional[str] = None,
        title: Optional[str] = None,
        type_uri: Optional[str] = None,
        instance: Optional[str] = None,
        **extensions: Any,
    ) -> Problem: ...

problem: _ProblemModule

# -----------------------------------------------------------------------------
# @std//sql.star
# -----------------------------------------------------------------------------

class Cursor(Iterator[Dict[str, Any]]): ...

class Tx:
    def query(self, query: str, **params: Any) -> List[Dict[str, Any]]: ...
    def query_one(self, query: str, **params: Any) -> Optional[Dict[str, Any]]: ...
    def exec(self, query: str, **params: Any) -> int: ...

class DB:
    def query(self, query: str, **params: Any) -> List[Dict[str, Any]]: ...
    def query_one(self, query: str, **params: Any) -> Optional[Dict[str, Any]]: ...
    def exec(self, query: str, **params: Any) -> int: ...
    def stream(self, query: str, **params: Any) -> Cursor: ...
    def tx(self, fn: Callable[[Tx], Any]) -> Any: ...
    def close(self) -> None: ...

class _SQLModule:
    def connect(
        self,
        driver: str,
        url: str,
        max_open: int = 25,
        max_idle: int = 5,
        idle_timeout: str = "5m",
        max_lifetime: str = "",
    ) -> DB: ...
    def postgres(
        self,
        url: str,
        max_open: int = 25,
        max_idle: int = 5,
        idle_timeout: str = "5m",
        max_lifetime: str = "",
    ) -> DB: ...
    def sqlserver(
        self,
        url: str,
        max_open: int = 25,
        max_idle: int = 5,
        idle_timeout: str = "5m",
        max_lifetime: str = "",
    ) -> DB: ...
    def sqlite(
        self,
        url: str,
        max_open: int = 25,
        max_idle: int = 5,
        idle_timeout: str = "5m",
        max_lifetime: str = "",
    ) -> DB: ...
    def mysql(
        self,
        url: str,
        max_open: int = 25,
        max_idle: int = 5,
        idle_timeout: str = "5m",
        max_lifetime: str = "",
    ) -> DB: ...

sql: _SQLModule

# -----------------------------------------------------------------------------
# @std//http.star
# -----------------------------------------------------------------------------

class Response:
    status: int
    ok: bool
    headers: Dict[str, str]

    def json(self) -> Any: ...
    def text(self) -> str: ...
    def bytes(self) -> bytes: ...

class HTTPClient:
    def get(self, url: str, headers: Optional[Dict[str, str]] = None, query: Optional[Dict[str, Any]] = None, timeout: str = "") -> Response: ...
    def post(self, url: str, body: Any = None, headers: Optional[Dict[str, str]] = None, timeout: str = "") -> Response: ...
    def put(self, url: str, body: Any = None, headers: Optional[Dict[str, str]] = None, timeout: str = "") -> Response: ...
    def patch(self, url: str, body: Any = None, headers: Optional[Dict[str, str]] = None, timeout: str = "") -> Response: ...
    def delete(self, url: str, headers: Optional[Dict[str, str]] = None, query: Optional[Dict[str, Any]] = None, timeout: str = "") -> Response: ...
    def request(self, method: str, url: str, body: Any = None, headers: Optional[Dict[str, str]] = None, query: Optional[Dict[str, Any]] = None, timeout: str = "") -> Response: ...

class _HTTPModule(HTTPClient):
    # 1xx Informational
    STATUS_CONTINUE: int
    STATUS_SWITCHING_PROTOCOLS: int
    STATUS_PROCESSING: int
    STATUS_EARLY_HINTS: int

    # 2xx Success
    STATUS_OK: int
    STATUS_CREATED: int
    STATUS_ACCEPTED: int
    STATUS_NON_AUTHORITATIVE_INFO: int
    STATUS_NO_CONTENT: int
    STATUS_RESET_CONTENT: int
    STATUS_PARTIAL_CONTENT: int
    STATUS_MULTI_STATUS: int
    STATUS_ALREADY_REPORTED: int
    STATUS_IM_USED: int

    # 3xx Redirection
    STATUS_MULTIPLE_CHOICES: int
    STATUS_MOVED_PERMANENTLY: int
    STATUS_FOUND: int
    STATUS_SEE_OTHER: int
    STATUS_NOT_MODIFIED: int
    STATUS_USE_PROXY: int
    STATUS_TEMPORARY_REDIRECT: int
    STATUS_PERMANENT_REDIRECT: int

    # 4xx Client Error
    STATUS_BAD_REQUEST: int
    STATUS_UNAUTHORIZED: int
    STATUS_PAYMENT_REQUIRED: int
    STATUS_FORBIDDEN: int
    STATUS_NOT_FOUND: int
    STATUS_METHOD_NOT_ALLOWED: int
    STATUS_NOT_ACCEPTABLE: int
    STATUS_PROXY_AUTH_REQUIRED: int
    STATUS_REQUEST_TIMEOUT: int
    STATUS_CONFLICT: int
    STATUS_GONE: int
    STATUS_LENGTH_REQUIRED: int
    STATUS_PRECONDITION_FAILED: int
    STATUS_PAYLOAD_TOO_LARGE: int
    STATUS_REQUEST_ENTITY_TOO_LARGE: int
    STATUS_REQUEST_URI_TOO_LONG: int
    STATUS_UNSUPPORTED_MEDIA_TYPE: int
    STATUS_REQUESTED_RANGE_NOT_SATISFIABLE: int
    STATUS_EXPECTATION_FAILED: int
    STATUS_TEAPOT: int
    STATUS_MISDIRECTED_REQUEST: int
    STATUS_UNPROCESSABLE_ENTITY: int
    STATUS_LOCKED: int
    STATUS_FAILED_DEPENDENCY: int
    STATUS_TOO_EARLY: int
    STATUS_UPGRADE_REQUIRED: int
    STATUS_PRECONDITION_REQUIRED: int
    STATUS_TOO_MANY_REQUESTS: int
    STATUS_REQUEST_HEADER_FIELDS_TOO_LARGE: int
    STATUS_UNAVAILABLE_FOR_LEGAL_REASONS: int

    # 5xx Server Error
    STATUS_INTERNAL_SERVER_ERROR: int
    STATUS_NOT_IMPLEMENTED: int
    STATUS_BAD_GATEWAY: int
    STATUS_SERVICE_UNAVAILABLE: int
    STATUS_GATEWAY_TIMEOUT: int
    STATUS_HTTP_VERSION_NOT_SUPPORTED: int
    STATUS_VARIANT_ALSO_NEGOTIATES: int
    STATUS_INSUFFICIENT_STORAGE: int
    STATUS_LOOP_DETECTED: int
    STATUS_NOT_EXTENDED: int
    STATUS_NETWORK_AUTHENTICATION_REQUIRED: int

    # HTTP Methods
    METHOD_GET: str
    METHOD_POST: str
    METHOD_PUT: str
    METHOD_PATCH: str
    METHOD_DELETE: str
    METHOD_OPTIONS: str
    METHOD_HEAD: str
    METHOD_CONNECT: str
    METHOD_TRACE: str

    # HTTP Headers
    HEADER_AUTHORIZATION: str
    HEADER_CONTENT_TYPE: str
    HEADER_ACCEPT: str
    HEADER_USER_AGENT: str
    HEADER_RETRY_AFTER: str
    HEADER_IF_NONE_MATCH: str
    HEADER_ETAG: str
    HEADER_LOCATION: str

    def client(self, base_url: str = "", headers: Optional[Dict[str, str]] = None, timeout: str = "15s") -> HTTPClient: ...
    def status_text(self, code: int) -> str: ...

http: _HTTPModule

# -----------------------------------------------------------------------------
# @std//stream.star
# -----------------------------------------------------------------------------

class Stream: ...

class _StreamModule:
    def sse(self, source: Any, event: str = "", retry: str = "", heartbeat: str = "15s", schema: Optional[Schema] = None) -> Stream: ...
    def ndjson(self, source: Any, flush_every: int = 1, schema: Optional[Schema] = None) -> Stream: ...
    def raw(self, source: Any, content_type: str = "application/octet-stream") -> Stream: ...

stream: _StreamModule

# -----------------------------------------------------------------------------
# @std//uuid.star
# -----------------------------------------------------------------------------

class _UUIDModule:
    def v4(self) -> str: ...
    def v7(self) -> str: ...
    def is_valid(self, value: str) -> bool: ...

uuid: _UUIDModule

# -----------------------------------------------------------------------------
# @std//encoding.star
# -----------------------------------------------------------------------------

class _EncodingModule:
    def base64_encode(self, data: Union[str, bytes]) -> str: ...
    def base64_decode(self, string: str) -> bytes: ...
    def base64_url_encode(self, data: Union[str, bytes]) -> str: ...
    def base64_url_decode(self, string: str) -> bytes: ...
    def hex_encode(self, data: Union[str, bytes]) -> str: ...
    def hex_decode(self, string: str) -> bytes: ...

encoding: _EncodingModule

# -----------------------------------------------------------------------------
# @std//crypto.star
# -----------------------------------------------------------------------------

class _CryptoModule:
    def sha256(self, data: str) -> str: ...
    def sha512(self, data: str) -> str: ...
    def hmac_sha256(self, key: str, data: str) -> str: ...
    def timing_safe_equal(self, a: str, b: str) -> bool: ...
    def random_bytes(self, length: int) -> bytes: ...

crypto: _CryptoModule

# -----------------------------------------------------------------------------
# @std//random.star
# -----------------------------------------------------------------------------

class _RandomModule:
    def int(self, min: int, max: int) -> int: ...
    def float(self) -> float: ...
    def choice(self, list: Sequence[Any]) -> Any: ...
    def shuffle(self, list: Sequence[Any]) -> List[Any]: ...

random: _RandomModule

# -----------------------------------------------------------------------------
# @std//regex.star
# -----------------------------------------------------------------------------

class _RegexModule:
    def match(self, pattern: str, string: str) -> bool: ...
    def find(self, pattern: str, string: str) -> Optional[str]: ...
    def replace(self, pattern: str, replacement: str, string: str) -> str: ...

regex: _RegexModule

# -----------------------------------------------------------------------------
# @std//env.star
# -----------------------------------------------------------------------------

class _EnvModule:
    """Access to host process environment variables with mapping syntax and typed parsing."""
    def __getitem__(self, key: str) -> str: ...
    def __contains__(self, key: str) -> bool: ...

    def get(self, key: str, default: Optional[str] = None) -> Optional[str]: ...
    def int(self, key: str, default: Optional[int] = None) -> int: ...
    def bool(self, key: str, default: Optional[bool] = None) -> bool: ...
    def float(self, key: str, default: Optional[float] = None) -> float: ...
    def list(self, key: str, default: Optional[List[str]] = None, sep: str = ",") -> List[str]: ...
    def dict(self) -> Dict[str, str]: ...

    # Aliases maintained for backwards compatibility
    def get_int(self, key: str, default: Optional[int] = None) -> int: ...
    def get_bool(self, key: str, default: Optional[bool] = None) -> bool: ...

env: _EnvModule

# -----------------------------------------------------------------------------
# @std//time.star
# -----------------------------------------------------------------------------

class Duration:
    nanoseconds: int
    microseconds: int
    milliseconds: int
    seconds: int
    minutes: int
    hours: int

class Time:
    year: int
    month: int
    day: int
    hour: int
    minute: int
    second: int
    nanosecond: int
    unix: int
    unix_nano: int

    def format(self, layout: str) -> str: ...
    def in_location(self, location: str) -> Time: ...
    def __add__(self, other: Duration) -> Time: ...
    def __sub__(self, other: Union[Time, Duration]) -> Union[Duration, Time]: ...
    def __lt__(self, other: Time) -> bool: ...
    def __le__(self, other: Time) -> bool: ...
    def __gt__(self, other: Time) -> bool: ...
    def __ge__(self, other: Time) -> bool: ...

class _TimeModule:
    # Duration unit constants exported by starlarktime
    nanosecond: Duration
    microsecond: Duration
    millisecond: Duration
    second: Duration
    minute: Duration
    hour: Duration

    def now(self) -> Time: ...
    def time(
        self,
        year: int,
        month: int = 1,
        day: int = 1,
        hour: int = 0,
        minute: int = 0,
        second: int = 0,
        nanosecond: int = 0,
        location: Optional[str] = None,
    ) -> Time: ...
    def parse_time(self, string: str, location: Optional[str] = None, format: Optional[str] = None) -> Time: ...
    def parse_duration(self, string: str) -> Duration: ...
    def from_timestamp(self, sec: int, nsec: int = 0) -> Time: ...
    def is_valid_timezone(self, location: str) -> bool: ...

time: _TimeModule

# -----------------------------------------------------------------------------
# @std//math.star
# -----------------------------------------------------------------------------

class _MathModule:
    e: float
    pi: float

    def acos(self, x: float) -> float: ...
    def acosh(self, x: float) -> float: ...
    def asin(self, x: float) -> float: ...
    def asinh(self, x: float) -> float: ...
    def atan(self, x: float) -> float: ...
    def atan2(self, y: float, x: float) -> float: ...
    def atanh(self, x: float) -> float: ...
    def ceil(self, x: float) -> int: ...
    def copysign(self, x: float, y: float) -> float: ...
    def cos(self, x: float) -> float: ...
    def cosh(self, x: float) -> float: ...
    def degrees(self, r: float) -> float: ...
    def exp(self, x: float) -> float: ...
    def fabs(self, x: float) -> float: ...
    def floor(self, x: float) -> int: ...
    def gamma(self, x: float) -> float: ...
    def hypot(self, x: float, y: float) -> float: ...
    def log(self, x: float, base: float = ...) -> float: ...
    def mod(self, x: float, y: float) -> float: ...
    def pow(self, x: float, y: float) -> float: ...
    def radians(self, d: float) -> float: ...
    def remainder(self, x: float, y: float) -> float: ...
    def round(self, x: float) -> int: ...
    def sin(self, x: float) -> float: ...
    def sinh(self, x: float) -> float: ...
    def sqrt(self, x: float) -> float: ...
    def tan(self, x: float) -> float: ...
    def tanh(self, x: float) -> float: ...

math: _MathModule

# -----------------------------------------------------------------------------
# @std//json.star
# -----------------------------------------------------------------------------

class _JSONModule:
    def decode(self, s: str, default: Any = ...) -> Any: ...
    def encode(self, val: Any) -> str: ...
    def encode_indent(self, val: Any, prefix: str = "", indent: str = "\t") -> str: ...
    def indent(self, s: str, prefix: str = "", indent: str = "\t") -> str: ...

json: _JSONModule