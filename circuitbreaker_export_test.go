package anthropic

func (cb *CircuitBreaker) TestAllow() error       { return cb.allow() }
func (cb *CircuitBreaker) TestRecordSuccess()      { cb.recordSuccess() }
func (cb *CircuitBreaker) TestRecordFailure()      { cb.recordFailure() }
func (cb *CircuitBreaker) TestState() CircuitState { return cb.state }
