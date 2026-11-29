# frozen_string_literal: true

ENV["RACK_ENV"] = "test"
ENV["SHORTENER_API"] = "http://shortener.test"

require "rack/test"
require "webmock/rspec"
require_relative "../app"

RSpec.configure do |c|
  c.include Rack::Test::Methods
  WebMock.disable_net_connect!
end
